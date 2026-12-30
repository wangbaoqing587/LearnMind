// Adapted from upstream internal/utils/security.go (MIT). See licenses/ThirdPartyNotices.txt.
package utils

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/net/http/httpproxy"
	"learnmind/internal/ipclass"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// restrictedHostnames contains hostnames that are blocked for SSRF prevention
var restrictedHostnames = []string{
	"localhost",
	"127.0.0.1",
	"::1",
	"0.0.0.0",
	"metadata.google.internal",
	"metadata.tencentyun.com",
	"metadata.aws.internal",
	// Docker-specific internal hostnames
	"host.docker.internal",
	"gateway.docker.internal",
	"kubernetes.docker.internal",
	// Kubernetes internal hostnames
	"kubernetes",
	"kubernetes.default",
	"kubernetes.default.svc",
	"kubernetes.default.svc.cluster.local",
}

// restrictedHostSuffixes contains hostname suffixes that are blocked
var restrictedHostSuffixes = []string{
	".local",
	".localhost",
	".internal",
	".corp",
	".lan",
	".home",
	".localdomain",
	// Kubernetes internal suffixes
	".svc.cluster.local",
	".pod.cluster.local",
}

// restrictedPorts contains non-HTTP service ports that user-controlled URLs
// must not reach. It is checked both during URL validation and again at dial
// time so dynamically discovered URLs cannot bypass the input boundary.
var restrictedPorts = map[string]bool{
	"22":    true, // SSH
	"23":    true, // Telnet
	"25":    true, // SMTP
	"445":   true, // SMB
	"3389":  true, // RDP
	"5432":  true, // PostgreSQL
	"3306":  true, // MySQL
	"6379":  true, // Redis
	"27017": true, // MongoDB
	"9200":  true, // Elasticsearch
	"2379":  true, // etcd
	"2380":  true, // etcd
	"8500":  true, // Consul
	"4001":  true, // etcd (old)
}

// isRestrictedIP checks if an IP address falls within any restricted range.
//
// The URLs guarded here come from end users, who get no opt-in for internal
// targets, so every class except ipclass.Public is restricted. Documentation
// ranges are included in that: they are unroutable, and a user-supplied URL
// has no legitimate reason to name one.
func isRestrictedIP(ip net.IP) (bool, string) {
	class, reason := ipclass.Classify(ip)
	if class == ipclass.Public {
		return false, ""
	}
	return true, reason
}

// ipLikePatterns contains regex patterns for detecting IP-like hostnames
// These catch various IP address obfuscation techniques
var ipLikePatterns = []*regexp.Regexp{
	// Standard IPv4: 192.168.1.1
	regexp.MustCompile(`^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$`),
	// Decimal IP: 3232235777 (equivalent to 192.168.1.1)
	regexp.MustCompile(`^\d{8,10}$`),
	// Octal IP: 0300.0250.0001.0001 or 0177.0.0.1
	regexp.MustCompile(`^0[0-7]+\.`),
	// Hex IP: 0xC0.0xA8.0x01.0x01 or 0x7f.0.0.1
	regexp.MustCompile(`(?i)^0x[0-9a-f]+\.`),
	// Mixed formats with hex: 0xC0A80101
	regexp.MustCompile(`(?i)^0x[0-9a-f]{6,8}$`),
	// IPv6 patterns
	regexp.MustCompile(`(?i)^[0-9a-f:]+::[0-9a-f:]*$`),
	regexp.MustCompile(`(?i)^[0-9a-f]{1,4}(:[0-9a-f]{1,4}){7}$`),
	// IPv4-mapped IPv6: ::ffff:192.168.1.1
	regexp.MustCompile(`(?i)^::ffff:\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$`),
	// Bracketed IPv6: [::1]
	regexp.MustCompile(`(?i)^\[[0-9a-f:]+\]$`),
}

// isIPLikeHostname checks if a hostname looks like an IP address in any format
// This catches obfuscation attempts like octal, hex, decimal, etc.
func isIPLikeHostname(hostname string) bool {
	for _, pattern := range ipLikePatterns {
		if pattern.MatchString(hostname) {
			return true
		}
	}
	return false
}

// isSSRFSafeURL validates a URL to prevent SSRF attacks
// It checks for:
// - Valid http/https protocol
// - Private IP addresses (10.x.x.x, 172.16-31.x.x, 192.168.x.x)
// - Loopback addresses (127.x.x.x, ::1)
// - Link-local addresses (169.254.x.x, fe80::)
// - Cloud metadata endpoints
// - Reserved hostnames (localhost, *.local, etc.)
func isSSRFSafeURL(rawURL string) (bool, string) {
	if rawURL == "" {
		return false, "URL is empty"
	}

	// Check URL length
	if len(rawURL) > 2048 {
		return false, "URL exceeds maximum length"
	}

	// Parse URL
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false, fmt.Sprintf("invalid URL format: %v", err)
	}

	// Only allow http and https
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return false, fmt.Sprintf("invalid scheme: %s (only http/https allowed)", scheme)
	}

	// Extract hostname
	hostname := parsed.Hostname()
	if hostname == "" {
		return false, "URL has no hostname"
	}
	hostnameLower := strings.ToLower(hostname)

	// Check against restricted hostnames
	for _, restricted := range restrictedHostnames {
		if hostnameLower == restricted {
			return false, fmt.Sprintf("hostname %s is restricted", hostname)
		}
	}

	// Check against restricted hostname suffixes
	for _, suffix := range restrictedHostSuffixes {
		if strings.HasSuffix(hostnameLower, suffix) {
			return false, fmt.Sprintf("hostname suffix %s is restricted", suffix)
		}
	}

	// STRICT MODE: Block all direct IP addresses in URLs (both IPv4 and IPv6).
	// This prevents IP-based SSRF attacks including obfuscation, tunneling, and
	// transition mechanism bypasses. Legitimate IPs should be whitelisted via
	// SSRF_WHITELIST env var; the whitelist is checked by ValidateURLForSSRF
	// before this function is called.
	ip := net.ParseIP(hostname)
	if ip != nil {
		return false, "direct IP address access is not allowed, use domain name or add to SSRF_WHITELIST"
	}

	// Also check for IP addresses in various formats that ParseIP might not catch
	// e.g., octal (0177.0.0.1), hex (0x7f.0.0.1), decimal (2130706433)
	if isIPLikeHostname(hostname) {
		return false, "IP-like hostname format is not allowed"
	}

	// Check for suspicious port numbers before resolving the host. The port
	// rule does not depend on the DNS answer, so a blocked port has to be
	// reported the same way whether or not the hostname resolves: otherwise a
	// proxied or intercepted resolver turns this verdict into a DNS failure
	// (or a restricted-IP verdict) and the caller loses the actionable reason.
	port := parsed.Port()
	if restrictedPorts[port] {
		return false, fmt.Sprintf("port %s is blocked for security reasons", port)
	}

	// Perform DNS resolution to check the resolved IP
	// This prevents DNS rebinding attacks where a domain resolves to internal IPs
	ips, err := net.LookupIP(hostname)
	if err != nil {
		return false, fmt.Sprintf("DNS resolution failed for hostname %s: cannot verify if it resolves to safe IP", hostname)
	}

	// Check if any resolved IP is restricted
	for _, resolvedIP := range ips {
		if restricted, reason := isRestrictedIP(resolvedIP); restricted {
			return false, fmt.Sprintf("hostname %s resolves to restricted IP %s: %s", hostname, resolvedIP.String(), reason)
		}
	}

	return true, ""
}

// SSRFSafeHTTPClientConfig contains configuration for the SSRF-safe HTTP client
type SSRFSafeHTTPClientConfig struct {
	SameOriginRedirectsOnly bool
	Timeout                 time.Duration
	MaxRedirects            int
	DisableKeepAlives       bool
	DisableCompression      bool
}

// DefaultSSRFSafeHTTPClientConfig returns the default configuration
func DefaultSSRFSafeHTTPClientConfig() SSRFSafeHTTPClientConfig {
	return SSRFSafeHTTPClientConfig{
		Timeout:            30 * time.Second,
		MaxRedirects:       10,
		DisableKeepAlives:  false,
		DisableCompression: false,
	}
}

// ErrSSRFRedirectBlocked is returned when a redirect target is blocked due to SSRF protection
var ErrSSRFRedirectBlocked = fmt.Errorf("redirect blocked: target URL failed SSRF validation")

// sameHTTPOrigin reports whether two URLs share scheme and host (port-aware).
func sameHTTPOrigin(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host)
}

// stripRedirectSensitiveHeaders removes credentials that must not follow a
// cross-host redirect (Go only strips Authorization/Cookie by default).
func stripRedirectSensitiveHeaders(req *http.Request) {
	for name := range req.Header {
		switch http.CanonicalHeaderKey(name) {
		case "Accept", "Accept-Language", "User-Agent":
		default:
			req.Header.Del(name)
		}
	}
	req.Host = ""
}

// NewSSRFSafeTransport builds an *http.Transport whose connections are guarded
// by SSRFSafeDialContext. The transport carries no per-request timeout and no
// redirect policy — those live on the *http.Client — so a single transport can
// be shared across many clients to pool keep-alive connections globally.
func NewSSRFSafeTransport(config SSRFSafeHTTPClientConfig) *http.Transport {
	return &http.Transport{
		DisableKeepAlives:  config.DisableKeepAlives,
		DisableCompression: config.DisableCompression,
		// Dial with SSRF protection - validates resolved IPs before connecting
		DialContext: SSRFSafeDialContext,
	}
}

// newSSRFCheckRedirect returns a CheckRedirect policy that enforces the redirect
// count limit, strips sensitive headers on cross-host hops, and re-validates
// every redirect target against SSRF protections.
func newSSRFCheckRedirect(maxRedirects int) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		// Check redirect count
		if len(via) >= maxRedirects {
			return fmt.Errorf("stopped after %d redirects", maxRedirects)
		}

		// Strip credentials when the redirect crosses hosts so connector
		// tokens (e.g. Yuque X-Auth-Token) cannot leak to a third party.
		if len(via) > 0 && !sameHTTPOrigin(via[0].URL, req.URL) {
			if via[0].Method != http.MethodGet && via[0].Method != http.MethodHead || via[0].Body != nil {
				return fmt.Errorf("%w: cross-origin request replay is forbidden", ErrSSRFRedirectBlocked)
			}
			stripRedirectSensitiveHeaders(req)
		}

		// Validate the redirect target URL for SSRF (whitelist-aware).
		// Even whitelisted hosts must use http/https to prevent scheme-based attacks.
		redirectScheme := strings.ToLower(req.URL.Scheme)
		if redirectScheme != "http" && redirectScheme != "https" {
			return fmt.Errorf("%w: invalid scheme %s", ErrSSRFRedirectBlocked, redirectScheme)
		}
		redirectHost := req.URL.Hostname()
		if redirectHost != "" && IsSSRFWhitelisted(redirectHost) {
			return nil
		}
		if err := validateURLForSSRFForOutbound(req.URL.String()); err != nil {
			return fmt.Errorf("%w: %w", ErrSSRFRedirectBlocked, err)
		}

		return nil
	}
}

// SSRFValidatingRoundTripper enforces the URL policy for every outbound
// request, including URLs discovered at runtime by SDKs (for example OAuth
// metadata) that never passed through an application handler. Dial-time checks
// remain necessary to pin DNS answers and cover transports that cannot accept
// this wrapper directly.
type SSRFValidatingRoundTripper struct {
	Base http.RoundTripper
}

func (t *SSRFValidatingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, fmt.Errorf("outbound request blocked: request URL is required")
	}
	if t == nil || t.Base == nil {
		return nil, fmt.Errorf("outbound request blocked: base transport is required")
	}
	if err := validateURLForSSRFForOutbound(req.URL.String()); err != nil {
		return nil, fmt.Errorf("outbound request blocked by SSRF policy: %w", err)
	}
	return t.Base.RoundTrip(req)
}

// NewSSRFSafeHTTPClientWithTransport wraps a caller-supplied transport in an
// *http.Client carrying the given timeout and the SSRF-aware redirect policy.
// Pass a transport from NewSSRFSafeTransport (optionally shared across clients)
// to reuse a single connection pool while keeping per-client timeouts.
func NewSSRFSafeHTTPClientWithTransport(
	config SSRFSafeHTTPClientConfig, transport http.RoundTripper,
) *http.Client {
	if transport == nil {
		transport = NewSSRFSafeTransport(config)
	}
	return &http.Client{
		Timeout:   config.Timeout,
		Transport: &SSRFValidatingRoundTripper{Base: transport},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if config.SameOriginRedirectsOnly && len(via) > 0 && !sameHTTPOrigin(via[0].URL, req.URL) {
				return fmt.Errorf("%w: cross-origin redirect is forbidden", ErrSSRFRedirectBlocked)
			}
			return newSSRFCheckRedirect(config.MaxRedirects)(req, via)
		},
	}
}

// NewSSRFSafeHTTPClient creates an HTTP client that validates redirect targets against SSRF protections.
// This prevents SSRF attacks via HTTP redirects where an attacker's server redirects to internal services.
// Each call builds a dedicated transport; callers that create many short-lived clients against the same
// upstream should share one NewSSRFSafeTransport via NewSSRFSafeHTTPClientWithTransport instead.
func NewSSRFSafeHTTPClient(config SSRFSafeHTTPClientConfig) *http.Client {
	return NewSSRFSafeHTTPClientWithTransport(config, NewSSRFSafeTransport(config))
}

// outboundDialTimeoutNanos caps how long SSRFSafeDialContext may spend
// establishing a TCP connection to an outbound (SSRF-validated) endpoint before
// giving up. A black-holed or otherwise unreachable endpoint should fail fast —
// if a dial takes longer than this, the remote service is effectively
// unavailable and the caller (e.g. the VLM/LLM client) can surface the error
// immediately instead of letting the UI show a misleading "thinking" state.
// Defaults to 5s. Stored as nanoseconds so it can be swapped atomically.
var outboundDialTimeoutNanos atomic.Int64

func init() {
	outboundDialTimeoutNanos.Store(int64(5 * time.Second))
}

// OutboundDialTimeout returns the current per-connection dial timeout.
func OutboundDialTimeout() time.Duration {
	return time.Duration(outboundDialTimeoutNanos.Load())
}

// SSRFSafeDialContext is a custom dial function that validates the resolved IP addresses
// before establishing a connection. This provides an additional layer of SSRF protection
// against DNS rebinding attacks during the connection phase.
func SSRFSafeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	// Parse host and port
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("invalid address %s: %w", addr, err)
	}

	// Whitelisted hosts bypass all dial-time SSRF checks, consistent with
	// ValidateURLForSSRF which skips isSSRFSafeURL for whitelisted hosts.
	// NOTE: This intentionally relaxes DNS-rebinding protection for whitelisted
	// hosts. Admins must ensure whitelisted domains are under their control.
	if IsSystemProxy(addr) || IsSSRFWhitelisted(host) {
		dialer := &net.Dialer{
			Timeout:   OutboundDialTimeout(),
			KeepAlive: 30 * time.Second,
		}
		return dialer.DialContext(ctx, network, addr)
	}
	// Whitelist-only mode refuses a non-whitelisted NAME before the lookup
	// below; an address is left to the checks that follow (#3378).
	if err := CheckDialWhitelistOnly(host); err != nil {
		return nil, fmt.Errorf("connection blocked: %w", err)
	}
	if restrictedPorts[port] {
		return nil, fmt.Errorf("connection blocked: port %s is restricted", port)
	}

	// Check if the host is a restricted hostname
	hostLower := strings.ToLower(host)
	for _, restricted := range restrictedHostnames {
		if hostLower == restricted {
			return nil, fmt.Errorf("connection blocked: hostname %s is restricted", host)
		}
	}
	for _, suffix := range restrictedHostSuffixes {
		if strings.HasSuffix(hostLower, suffix) {
			return nil, fmt.Errorf("connection blocked: hostname suffix %s is restricted", suffix)
		}
	}

	// Resolve the hostname once, validate every answer, and then dial one of
	// those exact IPs. Dialing the original hostname here would make the
	// standard dialer resolve it a second time, leaving a DNS-rebinding window
	// between validation and connection establishment.
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("DNS resolution failed for %s: %w", host, err)
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("DNS resolution returned no addresses for %s", host)
	}

	// Validate all resolved IPs
	for _, ipAddr := range ips {
		if restricted, reason := isRestrictedIP(ipAddr.IP); restricted {
			return nil, fmt.Errorf("connection blocked: %s resolves to restricted IP %s (%s)", host, ipAddr.IP.String(), reason)
		}
	}

	// If we get here, all IPs are safe. Pin the connection to the validated DNS
	// answers; TLS still uses the request hostname for SNI/certificate checks.
	dialer := &net.Dialer{
		Timeout:   OutboundDialTimeout(),
		KeepAlive: 30 * time.Second,
	}
	var lastErr error
	for _, ipAddr := range ips {
		pinnedAddr := net.JoinHostPort(ipAddr.IP.String(), port)
		conn, dialErr := dialer.DialContext(ctx, network, pinnedAddr)
		if dialErr == nil {
			return conn, nil
		}
		lastErr = dialErr
	}
	return nil, fmt.Errorf("failed to connect to validated addresses for %s: %w", host, lastErr)
}

var (
	// ssrfWhitelistOnce protects the cold-start ENV-only path. Once
	// SystemSettingService has called SetSSRFWhitelistFromRaw, the
	// atomic pointer below takes over and this Once is never observed
	// again — we keep it for tests (resetSSRFWhitelistForTest) and the
	// rare deployment that runs without DB-backed system_settings.
	ssrfWhitelistOnce sync.Once
	ssrfWhitelist     *ssrfWhitelistConfig

	// ssrfWhitelistAtomic is the runtime-tunable whitelist source.
	// SystemSettingService writes here at preload, on every Update,
	// and on every pubsub-driven reload (multi-replica fan-out). When
	// non-nil, it takes precedence over the ENV-only Once-cached
	// `ssrfWhitelist`. nil means "service hasn't pushed yet"; the
	// loadSSRFWhitelist fallback then reads ENV directly.
	//
	// We use atomic.Pointer so reads on the SSRF hot path
	// (ValidateURLForSSRF, called for every outgoing URL) are lock-free.
	ssrfWhitelistAtomic atomic.Pointer[ssrfWhitelistConfig]
)

type ssrfWhitelistConfig struct {
	exactHosts  map[string]bool // lowercase exact hostnames / IPs
	suffixHosts []string        // suffix matches (from "*.example.com" → ".example.com")
	cidrNets    []*net.IPNet    // CIDR ranges
}

// loadSSRFWhitelist returns the active whitelist config. Resolution
// order:
//  1. ssrfWhitelistAtomic — set by SystemSettingService whenever DB
//     ssrf.whitelist changes. This is the runtime-tunable path.
//  2. ENV fallback — sync.Once-cached parse of SSRF_WHITELIST and
//     SSRF_WHITELIST_EXTRA. Used during the startup window before
//     the service has finished its preload, and on deployments that
//     don't run system_settings (lite mode).
func loadSSRFWhitelist() *ssrfWhitelistConfig {
	if cur := ssrfWhitelistAtomic.Load(); cur != nil {
		return cur
	}
	ssrfWhitelistOnce.Do(func() {
		raw := os.Getenv("SSRF_WHITELIST")
		// SSRF_WHITELIST_EXTRA is merged in addition to SSRF_WHITELIST so that
		// deployment-managed defaults (e.g. docker-compose injected sidecar host
		// names like "searxng") aren't accidentally clobbered when an operator
		// overrides SSRF_WHITELIST in their .env.
		extra := os.Getenv("SSRF_WHITELIST_EXTRA")
		ssrfWhitelist = parseSSRFWhitelistRaw(mergeSSRFWhitelistRaws(raw, extra))
	})
	return ssrfWhitelist
}

// parseSSRFWhitelistRaw parses a comma-separated whitelist string into
// a config struct. Pure function; no env reads. Always returns a
// non-nil pointer so callers can blindly Load.
//
// Invalid entries (malformed CIDR like "10.0.0.0/333", wildcards
// without a "*." prefix, etc.) are dropped with a `[ssrf-whitelist]`
// log line rather than silently falling through to the exact-host
// branch. Falling through used to turn "10.0.0.0/333" into a literal
// host string that never matches anything — operators would believe
// the entry was active when in reality their SSRF check was unchanged.
//
// Callers that want hard rejection (e.g. ValidateSSRFWhitelistEntries
// for the system_settings Update path) should pre-validate before
// passing the raw string here.
func parseSSRFWhitelistRaw(raw string) *ssrfWhitelistConfig {
	cfg := &ssrfWhitelistConfig{
		exactHosts: make(map[string]bool),
	}
	if raw == "" {
		return cfg
	}
	for _, entry := range strings.Split(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		// CIDR range — entries containing '/' are exclusively CIDRs.
		// A parse failure must NOT fall through to the exact-host
		// branch (which would store "10.0.0.0/333" as a literal
		// hostname that can never match anything).
		if strings.Contains(entry, "/") {
			_, ipNet, err := net.ParseCIDR(entry)
			if err != nil {
				log.Printf("[ssrf-whitelist] dropping invalid CIDR entry %q: %v", entry, err)
				continue
			}
			cfg.cidrNets = append(cfg.cidrNets, ipNet)
			continue
		}
		// Wildcard domain: *.example.com
		if strings.HasPrefix(entry, "*.") {
			suffix := strings.ToLower(entry[1:]) // ".example.com"
			if len(suffix) <= 1 {
				log.Printf("[ssrf-whitelist] dropping bare wildcard entry %q (need *.<domain>)", entry)
				continue
			}
			cfg.suffixHosts = append(cfg.suffixHosts, suffix)
			continue
		}
		// Reject mid-string wildcards like "foo.*.bar" — they look
		// useful but neither parseSSRFWhitelistRaw nor IsSSRFWhitelisted
		// implement glob matching, so the entry would silently never
		// match. Surface it loudly.
		if strings.Contains(entry, "*") {
			log.Printf("[ssrf-whitelist] dropping unsupported wildcard pattern %q (only \"*.\" prefix is supported)", entry)
			continue
		}
		// Exact host or IP
		cfg.exactHosts[strings.ToLower(entry)] = true
	}
	return cfg
}

// mergeSSRFWhitelistRaws joins two comma-separated raw strings, dropping
// the comma when one side is empty. Exposed for the service layer's
// "merge SSRF_WHITELIST_EXTRA into the DB-backed list" code path.
func mergeSSRFWhitelistRaws(primary, extra string) string {
	primary = strings.TrimSpace(primary)
	extra = strings.TrimSpace(extra)
	switch {
	case primary == "" && extra == "":
		return ""
	case primary == "":
		return extra
	case extra == "":
		return primary
	default:
		return primary + "," + extra
	}
}

// IsSSRFWhitelisted checks whether the given hostname (or IP string) is
// covered by the SSRF_WHITELIST environment variable.
func IsSSRFWhitelisted(hostname string) bool {
	// One read of the whitelist for the whole decision: SetSSRFWhitelistFromRaw
	// can swap it between two loads, which would mix generations.
	wl := loadSSRFWhitelist()
	if whitelistedByName(wl, hostname) {
		return true
	}
	// Also resolve and check resolved IPs against CIDR whitelist — never in
	// whitelist-only mode, where a hostname outside the whitelist must not
	// reach DNS at all.
	if wl == nil || len(wl.cidrNets) == 0 || net.ParseIP(hostname) != nil || SSRFWhitelistOnlyEnabled() {
		return false
	}
	if ips, err := net.LookupIP(hostname); err == nil {
		for _, ip := range ips {
			for _, cidr := range wl.cidrNets {
				if cidr.Contains(ip) {
					return true
				}
			}
		}
	}
	return false
}

// isSSRFWhitelistedByName matches a host against the whitelist without any
// DNS query: exact and wildcard names, and CIDR entries for an IP literal.
func isSSRFWhitelistedByName(hostname string) bool {
	return whitelistedByName(loadSSRFWhitelist(), hostname)
}

// whitelistedByName is isSSRFWhitelistedByName against an already-loaded
// whitelist.
func whitelistedByName(wl *ssrfWhitelistConfig, hostname string) bool {
	if wl == nil {
		return false
	}
	lower := strings.ToLower(hostname)

	// Exact match
	if wl.exactHosts[lower] {
		return true
	}

	// Suffix / wildcard match
	for _, suffix := range wl.suffixHosts {
		if strings.HasSuffix(lower, suffix) || lower == suffix[1:] {
			return true
		}
	}

	// CIDR match (only when hostname looks like an IP)
	if ip := net.ParseIP(hostname); ip != nil {
		for _, cidr := range wl.cidrNets {
			if cidr.Contains(ip) {
				return true
			}
		}
	}
	return false
}

// SSRFWhitelistOnlyEnabled reports whether SSRF_DNS_WHITELIST_ONLY turns the
// whitelist into the whole egress policy: a host outside it is refused before
// any DNS query, and a hostname counts as whitelisted by name only, never by
// what it resolves to (#3378).
//
// The value is parsed with strconv.ParseBool, so 1/t/T/TRUE/true/True enable
// it and 0/f/F/FALSE/false/False disable it. A non-empty value that parses as
// neither enables it: silently leaving an egress lockdown off because an
// operator wrote "yes" is the one failure mode this control must not have.
func SSRFWhitelistOnlyEnabled() bool {
	raw := strings.TrimSpace(os.Getenv("SSRF_DNS_WHITELIST_ONLY"))
	if raw == "" {
		return false
	}
	parsed, err := strconv.ParseBool(raw)
	return err != nil || parsed
}

// ErrSSRFHostNotWhitelisted is what whitelist-only mode returns for a host
// outside SSRF_WHITELIST. It is raised before the name is resolved.
var ErrSSRFHostNotWhitelisted = errors.New("host is not in the SSRF whitelist")

// CheckSSRFWhitelistOnly refuses a host that whitelist-only mode does not
// admit. Paths that still hold the URL run it before resolving a name, so a
// host outside the whitelist never produces a DNS query; with the mode off it
// admits everything and the usual checks apply. An IP literal is judged here
// too: the URL layer is where "no direct IP" belongs.
func CheckSSRFWhitelistOnly(host string) error {
	if !SSRFWhitelistOnlyEnabled() || isSSRFWhitelistedByName(host) {
		return nil
	}
	return fmt.Errorf("%w: %s (SSRF_DNS_WHITELIST_ONLY is on; add it to SSRF_WHITELIST to allow it)",
		ErrSSRFHostNotWhitelisted, host)
}

// CheckDialWhitelistOnly is CheckSSRFWhitelistOnly for a dial address, and it
// judges hostnames only. An IP literal arriving at a dialer is either a name
// something else already resolved — gRPC's own resolver runs before the
// dialer it was given, so a whitelisted service name reaches this point as an
// address — or a literal the URL layer already refused. Refusing it again
// here would break clients whose whitelisted host was resolved for them,
// while adding nothing the URL layer does not already do.
func CheckDialWhitelistOnly(host string) error {
	if net.ParseIP(host) != nil {
		return nil
	}
	return CheckSSRFWhitelistOnly(host)
}

// ValidateURLForSSRF is the centralised entry-point that all handlers should
// call to validate a user-supplied URL. It first checks the SSRF_WHITELIST;
// whitelisted hosts skip the full isSSRFSafeURL check.
//
// rawURL may be a full URL ("https://example.com/v1") or a bare host/host:port
// (for cases like ReconnectDocReader). If a scheme is missing the function
// prepends "https://" before parsing so that net/url can extract the host.
//
// Returns nil when the URL is safe, or an error describing the problem.
func ValidateURLForSSRF(rawURL string) error {
	if rawURL == "" {
		return nil // callers that require non-empty should validate separately
	}

	// Normalise: if no scheme, prepend https:// so url.Parse works correctly.
	normalized := rawURL
	if !strings.Contains(normalized, "://") {
		normalized = "https://" + normalized
	}

	parsed, err := url.Parse(normalized)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	hostname := parsed.Hostname()
	if hostname == "" {
		return fmt.Errorf("URL has no hostname")
	}

	// A whitelist relaxes host/IP restrictions only. It must never turn other
	// schemes (file://, gopher://, etc.) into valid outbound request targets.
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("invalid scheme: %s (only http/https allowed)", scheme)
	}

	// If the host is whitelisted, skip the heavy checks.
	if IsSSRFWhitelisted(hostname) {
		return nil
	}

	// Whitelist-only mode stops here: the validation below resolves the name,
	// and a host outside the whitelist must not reach DNS (#3378).
	if err := CheckSSRFWhitelistOnly(hostname); err != nil {
		return err
	}

	// Delegate to the full SSRF validation (uses the normalised URL).
	if safe, reason := isSSRFSafeURL(normalized); !safe {
		return fmt.Errorf("SSRF validation failed: %s", reason)
	}
	return nil
}

// IsSystemProxy 判断是否为系统代理
func IsSystemProxy(host string) bool {
	proxyCfg := httpproxy.FromEnvironment()
	for _, proxyUrl := range []string{
		proxyCfg.HTTPProxy,
		proxyCfg.HTTPSProxy,
	} {
		if proxyUrl == "" {
			continue
		}
		if parse, err := url.Parse(proxyUrl); err == nil {
			if parse.Host == host {
				return true
			}
		}
	}
	return false
}
