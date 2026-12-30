// Adapted from upstream internal/infrastructure/docparser/markdown_image_scanner.go (MIT). See licenses/ThirdPartyNotices.txt.
package docparser

func isEscaped(s string, pos int) bool {
	backslashes := 0
	for i := pos - 1; i >= 0 && s[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 1
}
