package course

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

var foldCase = cases.Fold()

// normalizeAnswer applies the comparison rules documented in docs/format.md.
func normalizeAnswer(s string, acceptMissingDiacritics bool) string {
	s = foldCase.String(norm.NFC.String(s))
	s = strings.Join(strings.Fields(s), " ")
	s = strings.TrimSpace(strings.TrimLeft(s, "¿¡"))
	s = strings.TrimSpace(strings.TrimRight(s, ".!?"))
	if acceptMissingDiacritics {
		s = stripDiacritics(s)
	}
	return s
}

func stripDiacritics(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}
