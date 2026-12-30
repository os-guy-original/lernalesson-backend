package course

import (
	"errors"
	"fmt"
	"strings"
)

const blankMarker = "___"

func compileExercise(se sourceExercise, lexemes map[string]Lexeme, sentences map[string]Sentence, normalization Normalization) (Exercise, error) {
	typ := cleanText(se.Type)
	var (
		ex  Exercise
		err error
	)
	switch typ {
	case "multiple_choice":
		ex, err = compileMultipleChoice(se, lexemes, sentences)
	case "translate":
		ex, err = compileTranslate(se, sentences, normalization)
	case "word_bank":
		ex, err = compileWordBank(se, sentences, normalization)
	case "fill_blank":
		ex, err = compileFillBlank(se, sentences, normalization)
	case "match_pairs":
		ex, err = compileMatchPairs(se, lexemes)
	case "listen_choice":
		ex, err = compileListenChoice(se, lexemes, sentences)
	case "listen_word_bank":
		ex, err = compileListenWordBank(se, sentences, normalization)
	case "dictation":
		ex, err = compileDictation(se, sentences, normalization)
	default:
		return Exercise{}, fmt.Errorf("unknown exercise type %q", se.Type)
	}
	if err != nil {
		return Exercise{}, fmt.Errorf("%s: %w", typ, err)
	}
	ex.Explanation = cleanText(se.Explanation)
	return ex, nil
}

func compileMultipleChoice(se sourceExercise, lexemes map[string]Lexeme, sentences map[string]Sentence) (Exercise, error) {
	if cleanText(se.Sentence) != "" || cleanText(se.Direction) != "" || len(se.Accepted) > 0 || len(se.Lexemes) > 0 {
		return Exercise{}, errors.New("only accepts prompt, choices, answer, explanation")
	}
	if se.Prompt == nil {
		return Exercise{}, errors.New("prompt is required")
	}
	p := Prompt{
		Text:     cleanText(se.Prompt.Text),
		Lexeme:   cleanText(se.Prompt.Lexeme),
		Sentence: cleanText(se.Prompt.Sentence),
	}
	set := 0
	for _, v := range []string{p.Text, p.Lexeme, p.Sentence} {
		if v != "" {
			set++
		}
	}
	if set != 1 {
		return Exercise{}, errors.New("prompt must set exactly one of text, lexeme, sentence")
	}
	if p.Lexeme != "" {
		if _, ok := lexemes[p.Lexeme]; !ok {
			return Exercise{}, fmt.Errorf("prompt: unknown lexeme %q", p.Lexeme)
		}
	}
	if p.Sentence != "" {
		if _, ok := sentences[p.Sentence]; !ok {
			return Exercise{}, fmt.Errorf("prompt: unknown sentence %q", p.Sentence)
		}
	}
	choices, answer, err := compileChoices(se)
	if err != nil {
		return Exercise{}, err
	}
	return Exercise{Type: "multiple_choice", Prompt: p, Choices: choices, Answer: answer}, nil
}

func compileListenChoice(se sourceExercise, lexemes map[string]Lexeme, sentences map[string]Sentence) (Exercise, error) {
	if cleanText(se.Sentence) != "" || cleanText(se.Direction) != "" || len(se.Accepted) > 0 || len(se.Lexemes) > 0 {
		return Exercise{}, errors.New("only accepts prompt, choices, answer, explanation")
	}
	if se.Prompt == nil {
		return Exercise{}, errors.New("prompt is required")
	}
	p := Prompt{
		Text:     cleanText(se.Prompt.Text),
		Lexeme:   cleanText(se.Prompt.Lexeme),
		Sentence: cleanText(se.Prompt.Sentence),
	}
	if p.Text != "" {
		return Exercise{}, errors.New("prompt must reference an audio lexeme or sentence")
	}
	set := 0
	for _, v := range []string{p.Lexeme, p.Sentence} {
		if v != "" {
			set++
		}
	}
	if set != 1 {
		return Exercise{}, errors.New("prompt must set exactly one of lexeme, sentence")
	}
	if p.Lexeme != "" {
		lx, ok := lexemes[p.Lexeme]
		if !ok {
			return Exercise{}, fmt.Errorf("prompt: unknown lexeme %q", p.Lexeme)
		}
		if lx.Audio == "" {
			return Exercise{}, fmt.Errorf("prompt: lexeme %q has no audio", p.Lexeme)
		}
	}
	if p.Sentence != "" {
		sn, ok := sentences[p.Sentence]
		if !ok {
			return Exercise{}, fmt.Errorf("prompt: unknown sentence %q", p.Sentence)
		}
		if sn.Audio == "" {
			return Exercise{}, fmt.Errorf("prompt: sentence %q has no audio", p.Sentence)
		}
	}
	choices, answer, err := compileChoices(se)
	if err != nil {
		return Exercise{}, err
	}
	return Exercise{Type: "listen_choice", Prompt: p, Choices: choices, Answer: answer}, nil
}

func compileChoices(se sourceExercise) ([]string, string, error) {
	choices, err := cleanChoices(se.Choices)
	if err != nil {
		return nil, "", err
	}
	answer := cleanText(se.Answer)
	if answer == "" {
		return nil, "", errors.New("answer is required")
	}
	if !contains(choices, answer) {
		return nil, "", fmt.Errorf("answer %q is not one of the choices", answer)
	}
	return choices, answer, nil
}

func compileTranslate(se sourceExercise, sentences map[string]Sentence, normalization Normalization) (Exercise, error) {
	if se.Prompt != nil || len(se.Choices) > 0 || len(se.Lexemes) > 0 || cleanText(se.Answer) != "" {
		return Exercise{}, errors.New("only accepts sentence, direction, accepted, explanation")
	}
	sid := cleanText(se.Sentence)
	if sid == "" {
		return Exercise{}, errors.New("sentence is required")
	}
	sn, ok := sentences[sid]
	if !ok {
		return Exercise{}, fmt.Errorf("unknown sentence %q", sid)
	}
	dir := cleanText(se.Direction)
	var (
		prompt    string
		canonical []string
	)
	switch dir {
	case "base_to_target":
		prompt = sn.Translations[0]
		canonical = []string{sn.Text}
	case "target_to_base":
		prompt = sn.Text
		canonical = sn.Translations
	default:
		return Exercise{}, fmt.Errorf("direction must be base_to_target or target_to_base, got %q", se.Direction)
	}
	accepted, err := cleanAccepted(se.Accepted, canonical)
	if err != nil {
		return Exercise{}, err
	}
	return Exercise{
		Type:      "translate",
		Sentence:  sid,
		Direction: dir,
		Prompt:    prompt,
		Accepted:  accepted,
		Warnings:  buildWarnings(accepted, normalization),
	}, nil
}

func compileWordBank(se sourceExercise, sentences map[string]Sentence, normalization Normalization) (Exercise, error) {
	if se.Prompt != nil || len(se.Choices) > 0 || cleanText(se.Answer) != "" || cleanText(se.Direction) != "" || len(se.Lexemes) > 0 {
		return Exercise{}, errors.New("only accepts sentence, accepted, explanation")
	}
	sid := cleanText(se.Sentence)
	if sid == "" {
		return Exercise{}, errors.New("sentence is required")
	}
	sn, ok := sentences[sid]
	if !ok {
		return Exercise{}, fmt.Errorf("unknown sentence %q", sid)
	}
	tokens := strings.Fields(sn.Text)
	if len(tokens) < 2 {
		return Exercise{}, fmt.Errorf("sentence %q needs at least two words for word_bank", sid)
	}
	accepted, err := cleanAccepted(se.Accepted, []string{sn.Text})
	if err != nil {
		return Exercise{}, err
	}
	return Exercise{
		Type:     "word_bank",
		Sentence: sid,
		Prompt:   sn.Translations[0],
		Tokens:   tokens,
		Accepted: accepted,
		Warnings: buildWarnings(accepted, normalization),
	}, nil
}

func compileListenWordBank(se sourceExercise, sentences map[string]Sentence, normalization Normalization) (Exercise, error) {
	if se.Prompt != nil || len(se.Choices) > 0 || cleanText(se.Answer) != "" || cleanText(se.Direction) != "" || len(se.Lexemes) > 0 {
		return Exercise{}, errors.New("only accepts sentence, accepted, explanation")
	}
	sid := cleanText(se.Sentence)
	if sid == "" {
		return Exercise{}, errors.New("sentence is required")
	}
	sn, ok := sentences[sid]
	if !ok {
		return Exercise{}, fmt.Errorf("unknown sentence %q", sid)
	}
	if sn.Audio == "" {
		return Exercise{}, fmt.Errorf("sentence %q has no audio", sid)
	}
	tokens := strings.Fields(sn.Text)
	if len(tokens) < 2 {
		return Exercise{}, fmt.Errorf("sentence %q needs at least two words for listen_word_bank", sid)
	}
	accepted, err := cleanAccepted(se.Accepted, []string{sn.Text})
	if err != nil {
		return Exercise{}, err
	}
	return Exercise{
		Type:     "listen_word_bank",
		Sentence: sid,
		Tokens:   tokens,
		Accepted: accepted,
		Warnings: buildWarnings(accepted, normalization),
	}, nil
}

func compileDictation(se sourceExercise, sentences map[string]Sentence, normalization Normalization) (Exercise, error) {
	if se.Prompt != nil || len(se.Choices) > 0 || cleanText(se.Answer) != "" || cleanText(se.Direction) != "" || len(se.Lexemes) > 0 {
		return Exercise{}, errors.New("only accepts sentence, accepted, explanation")
	}
	sid := cleanText(se.Sentence)
	if sid == "" {
		return Exercise{}, errors.New("sentence is required")
	}
	sn, ok := sentences[sid]
	if !ok {
		return Exercise{}, fmt.Errorf("unknown sentence %q", sid)
	}
	if sn.Audio == "" {
		return Exercise{}, fmt.Errorf("sentence %q has no audio", sid)
	}
	accepted, err := cleanAccepted(se.Accepted, []string{sn.Text})
	if err != nil {
		return Exercise{}, err
	}
	return Exercise{
		Type:     "dictation",
		Sentence: sid,
		Accepted: accepted,
		Warnings: buildWarnings(accepted, normalization),
	}, nil
}

func compileFillBlank(se sourceExercise, sentences map[string]Sentence, normalization Normalization) (Exercise, error) {
	if se.Prompt != nil || cleanText(se.Direction) != "" || len(se.Lexemes) > 0 {
		return Exercise{}, errors.New("only accepts sentence, answer, choices, accepted, explanation")
	}
	sid := cleanText(se.Sentence)
	if sid == "" {
		return Exercise{}, errors.New("sentence is required")
	}
	sn, ok := sentences[sid]
	if !ok {
		return Exercise{}, fmt.Errorf("unknown sentence %q", sid)
	}
	answer := cleanText(se.Answer)
	if answer == "" {
		return Exercise{}, errors.New("answer is required")
	}
	if strings.Contains(sn.Text, blankMarker) {
		return Exercise{}, fmt.Errorf("sentence %q already contains the blank marker %q", sid, blankMarker)
	}
	if !strings.Contains(sn.Text, answer) {
		return Exercise{}, fmt.Errorf("answer %q does not appear in sentence %q", answer, sid)
	}
	blanked := strings.Replace(sn.Text, answer, blankMarker, 1)

	var choices []string
	if len(se.Choices) > 0 {
		var err error
		choices, err = cleanChoices(se.Choices)
		if err != nil {
			return Exercise{}, err
		}
		if !contains(choices, answer) {
			return Exercise{}, fmt.Errorf("answer %q is not one of the choices", answer)
		}
	}
	accepted, err := cleanAccepted(se.Accepted, []string{answer})
	if err != nil {
		return Exercise{}, err
	}
	return Exercise{
		Type:     "fill_blank",
		Sentence: sid,
		Text:     blanked,
		Answer:   answer,
		Choices:  choices,
		Accepted: accepted,
		Warnings: buildWarnings(accepted, normalization),
	}, nil
}

func compileMatchPairs(se sourceExercise, lexemes map[string]Lexeme) (Exercise, error) {
	if se.Prompt != nil || len(se.Choices) > 0 || cleanText(se.Answer) != "" || cleanText(se.Sentence) != "" || cleanText(se.Direction) != "" || len(se.Accepted) > 0 {
		return Exercise{}, errors.New("only accepts lexemes, explanation")
	}
	ids := cleanList(se.Lexemes)
	if len(ids) < 2 {
		return Exercise{}, errors.New("at least two lexemes are required")
	}
	seenIDs := map[string]bool{}
	seenTargets := map[string]bool{}
	seenBases := map[string]bool{}
	pairs := make([]Pair, 0, len(ids))
	for _, id := range ids {
		if seenIDs[id] {
			return Exercise{}, fmt.Errorf("lexeme %q is listed twice", id)
		}
		seenIDs[id] = true
		lx, ok := lexemes[id]
		if !ok {
			return Exercise{}, fmt.Errorf("unknown lexeme %q", id)
		}
		target := lx.Text
		base := lx.Translations[0]
		if seenTargets[target] {
			return Exercise{}, fmt.Errorf("target word %q appears twice", target)
		}
		if seenBases[base] {
			return Exercise{}, fmt.Errorf("base word %q appears twice", base)
		}
		seenTargets[target] = true
		seenBases[base] = true
		pairs = append(pairs, Pair{Target: target, Base: base})
	}
	return Exercise{Type: "match_pairs", Pairs: pairs}, nil
}

func cleanChoices(in []string) ([]string, error) {
	if len(in) < 2 {
		return nil, errors.New("at least two choices are required")
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for i, c := range in {
		v := cleanText(c)
		if v == "" {
			return nil, fmt.Errorf("choices[%d] is empty", i)
		}
		if seen[v] {
			return nil, fmt.Errorf("choice %q appears twice", v)
		}
		seen[v] = true
		out = append(out, v)
	}
	return out, nil
}

func cleanAccepted(extras, base []string) ([]string, error) {
	out := make([]string, 0, len(base)+len(extras))
	for _, b := range base {
		v := cleanText(b)
		if v == "" {
			return nil, errors.New("accepted answer is empty")
		}
		if !contains(out, v) {
			out = append(out, v)
		}
	}
	for i, e := range extras {
		v := cleanText(e)
		if v == "" {
			return nil, fmt.Errorf("accepted[%d] is empty", i)
		}
		if !contains(out, v) {
			out = append(out, v)
		}
	}
	return out, nil
}
