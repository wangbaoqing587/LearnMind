// Adapted from upstream internal/types/knowledgebase.go (MIT). See licenses/ThirdPartyNotices.txt.
package types

import (
	"learnmind/internal/utils"
	"strings"
)

func ParseStorageBackendPath(path string) (backendID, providerPath string, ok bool) {
	return utils.SplitStorageBackendPath(path)
}

// ParseProviderScheme extracts the provider from a provider:// scheme path.
// e.g. "minio://bucket/key" → "minio", "local://tenant/file.pdf" → "local"
// Returns "" if the path does not use a known provider scheme.
func ParseProviderScheme(filePath string) string {
	if _, inner, ok := ParseStorageBackendPath(filePath); ok {
		filePath = inner
	}
	for _, provider := range []string{"local", "minio", "cos", "tos", "s3", "oss", "ks3", "obs", "dummy"} {
		if strings.HasPrefix(filePath, provider+"://") {
			return provider
		}
	}
	return ""
}
