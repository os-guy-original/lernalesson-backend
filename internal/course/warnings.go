package course

import (
	"fmt"
	"strings"
	"unicode"
)

func buildWarnings(accepted []string, normalization Normalization) []Warning {
	acceptedKeys := make(map[string]bool, len(accepted))
	for _, a := range accepted {
		acceptedKeys[normalizeAnswer(a, normalization.AcceptMissingDiacritics)] = true
	}
	seen := map[string]bool{}
	var out []Warning
	add := func(answer, message string) {
		answer = cleanText(answer)
		key := normalizeAnswer(answer, normalization.AcceptMissingDiacritics)
		if key == "" || acceptedKeys[key] || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, Warning{Answer: answer, Message: message, Count: 1})
	}

	for _, canonical := range accepted {
		tokens := strings.Fields(canonical)
		if len(tokens) < 2 {
			continue
		}
		for i, token := range tokens {
			variant := make([]string, 0, len(tokens)-1)
			variant = append(variant, tokens[:i]...)
			variant = append(variant, tokens[i+1:]...)
			add(strings.Join(variant, " "), fmt.Sprintf("Missing %q.", wordForMessage(token)))
		}
		for i := 0; i+1 < len(tokens); i++ {
			if tokens[i] == tokens[i+1] {
				continue
			}
			variant := make([]string, len(tokens))
			copy(variant, tokens)
			variant[i], variant[i+1] = variant[i+1], variant[i]
			add(strings.Join(variant, " "), "Check the word order.")
		}
		if stripped := stripDiacritics(canonical); stripped != canonical {
			add(stripped, "Check the accents.")
		}
	}
	return out
}

func wordForMessage(token string) string {
	trimmed := strings.TrimFunc(token, unicode.IsPunct)
	if trimmed == "" {
		return token
	}
	return trimmed
}
