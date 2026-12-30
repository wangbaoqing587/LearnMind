// Adapted from upstream internal/types/context_helpers.go (MIT). See licenses/ThirdPartyNotices.txt.
package types

import (
	"context"
)

// UserIDFromContext extracts the user ID string from ctx.
func UserIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(UserIDContextKey).(string)
	return v, ok && v != ""
}

// SessionIDFromContext extracts the current session ID from ctx.
// Returns ("", false) when the key is absent or the value is not a non-empty string.
func SessionIDFromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	v, ok := ctx.Value(SessionIDContextKey).(string)
	return v, ok && v != ""
}

// LLMCallMetadataFromContext returns the cache-observability labels attached
// by the orchestration layer.
func LLMCallMetadataFromContext(ctx context.Context) (purpose, prefixFingerprint string) {
	if ctx == nil {
		return "", ""
	}
	purpose, _ = ctx.Value(LLMCallPurposeContextKey).(string)
	prefixFingerprint, _ = ctx.Value(LLMPromptPrefixFingerprintContextKey).(string)
	return purpose, prefixFingerprint
}
