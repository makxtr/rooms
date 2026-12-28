package text

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func Clean(s string, maxRunes int) (string, bool) {
	if !utf8.ValidString(s) {
		return "", false
	}

	s = strings.TrimSpace(s)

	n := utf8.RuneCountInString(s)
	if n == 0 || n > maxRunes {
		return "", false
	}

	for _, r := range s {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return "", false
		}
	}

	return s, true
}
