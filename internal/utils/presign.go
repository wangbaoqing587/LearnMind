// Adapted from upstream internal/utils/presign.go (MIT). See licenses/ThirdPartyNotices.txt.
package utils

import (
	"strings"
)

// SplitStorageBackendPath is shared by storage resolution and authorization.
// A malformed wrapper must never be interpreted as a provider path.
func SplitStorageBackendPath(path string) (backendID, providerPath string, ok bool) {
	rest, ok := strings.CutPrefix(path, "storage://")
	if !ok {
		return "", "", false
	}
	id, inner, ok := strings.Cut(rest, "/")
	if !ok || strings.TrimSpace(id) == "" || inner == "" {
		return "", "", false
	}
	return id, inner, true
}
