package course

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCompileExample(t *testing.T) {
	c, err := Compile("../../examples/es-from-en")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}

	m := c.Manifest
	if m.Format != 1 || m.ID != "es-from-en" || m.Name != "Spanish" {
		t.Fatalf("unexpected manifest: %+v", m)
	}
	if m.Target != "es" || m.Base != "en" || m.Version != "0.1.0" || m.License != "CC-BY-SA-4.0" {
		t.Fatalf("unexpected manifest languages/license/version: %+v", m)
	}
	if m.Normalization.AcceptMissingDiacritics {
		t.Fatal("acceptMissingDiacritics should default to false")
	}

	if len(c.Lexemes) != 4 {
		t.Fatalf("got %d lexemes, want 4", len(c.Lexemes))
	}
	if got := c.Lexemes[0].Audio; got != "audio/es/casa.opus" {
		t.Fatalf("lexeme audio = %q", got)
	}
	if len(c.Sentences) != 3 || c.Sentences[0].Audio != "audio/es/0001.opus" {
		t.Fatalf("unexpected sentences: %+v", c.Sentences)
	}
	if len(c.Guidebooks) != 1 || c.Guidebooks[0].Path != "content/guidebook/food.md" {
		t.Fatalf("unexpected guidebooks: %+v", c.Guidebooks)
	}
	if len(c.Assets) != 4 || c.Assets[0].Path != "audio/es/0001.opus" {
		t.Fatalf("unexpected assets: %+v", c.Assets)
	}

	if len(c.Units) != 1 {
		t.Fatalf("got %d units, want 1", len(c.Units))
	}
	u := c.Units[0]
	if u.ID != "es-from-en/a1/u1-food" || u.BundlePath != "content/units/a1-u1-food.json" {
		t.Fatalf("unexpected unit: %+v", u)
	}
	if u.Guidebook != "content/guidebook/food.md" {
		t.Fatalf("unit guidebook = %q", u.Guidebook)
	}
	if len(u.Lessons) != 2 {
		t.Fatalf("got %d lessons, want 2", len(u.Lessons))
	}

	ex := u.Lessons[0].Exercises
	if len(ex) != 5 {
		t.Fatalf("got %d exercises, want 5", len(ex))
	}
	if ex[0].Type != "multiple_choice" || ex[0].Answer != "bread" {
		t.Fatalf("unexpected multiple_choice: %+v", ex[0])
	}
	if p, ok := ex[0].Prompt.(Prompt); !ok || p.Lexeme != "lex.es.pan" {
		t.Fatalf("unexpected multiple_choice prompt: %#v", ex[0].Prompt)
	}
	if ex[0].Explanation != "pan means bread." {
		t.Fatalf("explanation = %q", ex[0].Explanation)
	}

	tr := ex[1]
	if tr.Type != "translate" || tr.Prompt != "The bread is good." || tr.Direction != "base_to_target" {
		t.Fatalf("unexpected translate: %+v", tr)
	}
	if want := []string{"El pan es bueno.", "El pan está bueno."}; !reflect.DeepEqual(tr.Accepted, want) {
		t.Fatalf("translate accepted = %v, want %v", tr.Accepted, want)
	}
	if !hasWarning(tr.Warnings, Warning{Answer: "El pan bueno.", Message: `Missing "es".`, Count: 1}) {
		t.Fatalf("translate warnings missing missing-word warning: %+v", tr.Warnings)
	}

	wb := ex[2]
	if wb.Type != "word_bank" || wb.Prompt != "The bread is good." {
		t.Fatalf("unexpected word_bank: %+v", wb)
	}
	if want := []string{"El", "pan", "es", "bueno."}; !reflect.DeepEqual(wb.Tokens, want) {
		t.Fatalf("tokens = %v, want %v", wb.Tokens, want)
	}
	if want := []string{"El pan es bueno."}; !reflect.DeepEqual(wb.Accepted, want) {
		t.Fatalf("word_bank accepted = %v, want %v", wb.Accepted, want)
	}

	fb := ex[3]
	if fb.Type != "fill_blank" || fb.Text != "El pan es ___." || fb.Answer != "bueno" {
		t.Fatalf("unexpected fill_blank: %+v", fb)
	}
	if want := []string{"bueno", "grande", "casa"}; !reflect.DeepEqual(fb.Choices, want) {
		t.Fatalf("fill_blank choices = %v, want %v", fb.Choices, want)
	}

	mp := ex[4]
	wantPairs := []Pair{
		{Target: "pan", Base: "bread"},
		{Target: "agua", Base: "water"},
		{Target: "casa", Base: "house"},
	}
	if mp.Type != "match_pairs" || !reflect.DeepEqual(mp.Pairs, wantPairs) {
		t.Fatalf("unexpected match_pairs: %+v", mp)
	}

	l2 := u.Lessons[1].Exercises
	if p, ok := l2[0].Prompt.(Prompt); !ok || p.Sentence != "sent.es.0002" {
		t.Fatalf("unexpected l2 multiple_choice prompt: %#v", l2[0].Prompt)
	}
	if l2[1].Direction != "target_to_base" || l2[1].Prompt != "La casa es grande." {
		t.Fatalf("unexpected l2 translate: %+v", l2[1])
	}
	if want := []string{"The house is big."}; !reflect.DeepEqual(l2[1].Accepted, want) {
		t.Fatalf("l2 translate accepted = %v, want %v", l2[1].Accepted, want)
	}
	if l2[2].Answer != "buena" || l2[2].Text != "El agua es ___." {
		t.Fatalf("unexpected l2 fill_blank: %+v", l2[2])
	}
	if len(l2[2].Warnings) != 0 {
		t.Fatalf("single-word fill_blank should not have warnings: %+v", l2[2].Warnings)
	}
}

func TestCompileSpanishA1(t *testing.T) {
	c, err := Compile("../../examples/es-a1")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if c.Manifest.ID != "es-a1" || c.Manifest.Target != "es" || c.Manifest.Base != "en" || c.Manifest.License != "AGPL-3.0-only" {
		t.Fatalf("unexpected manifest: %+v", c.Manifest)
	}
	if len(c.Units) != 8 || len(c.Guidebooks) != 8 {
		t.Fatalf("got %d units and %d guidebooks, want 8 each", len(c.Units), len(c.Guidebooks))
	}
	if len(c.Lexemes) < 250 || len(c.Sentences) < 300 {
		t.Fatalf("got %d lexemes and %d sentences, want at least 250 and 300", len(c.Lexemes), len(c.Sentences))
	}
}

func TestCompileListeningExercises(t *testing.T) {
	files := baseCourse()
	files["content/lexemes.yaml"] = strings.Replace(files["content/lexemes.yaml"], "text: pan", "text: pan\n    audio: audio/es/pan.opus", 1)
	files["content/sentences.yaml"] = strings.Replace(files["content/sentences.yaml"], "text: El pan es bueno.", "text: El pan es bueno.\n    audio: audio/es/0001.opus", 1)
	files["assets/audio/es/pan.opus"] = "pan"
	files["assets/audio/es/0001.opus"] = "sentence"
	files["units/a.yaml"] = `id: es-from-en/u1
title: Unit one
lessons:
  - id: es-from-en/u1/l1
    title: Lesson one
    introduces: [lex.es.pan, sent.es.0001]
    exercises:
      - type: listen_choice
        prompt: { lexeme: lex.es.pan }
        choices: [bread, water]
        answer: bread
      - type: listen_choice
        prompt: { sentence: sent.es.0001 }
        choices: [The bread is good., The water is good.]
        answer: The bread is good.
      - type: listen_word_bank
        sentence: sent.es.0001
        accepted: [El pan está bueno.]
      - type: dictation
        sentence: sent.es.0001
`
	c, err := Compile(writeCourse(t, files))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	ex := c.Units[0].Lessons[0].Exercises
	if len(ex) != 4 {
		t.Fatalf("got %d exercises, want 4", len(ex))
	}
	lc := ex[0]
	if lc.Type != "listen_choice" || lc.Answer != "bread" || !reflect.DeepEqual(lc.Choices, []string{"bread", "water"}) {
		t.Fatalf("unexpected lexeme listen_choice: %+v", lc)
	}
	if p, ok := lc.Prompt.(Prompt); !ok || p.Lexeme != "lex.es.pan" || p.Text != "" || p.Sentence != "" {
		t.Fatalf("unexpected lexeme listen_choice prompt: %#v", lc.Prompt)
	}
	ls := ex[1]
	if ls.Type != "listen_choice" || ls.Answer != "The bread is good." {
		t.Fatalf("unexpected sentence listen_choice: %+v", ls)
	}
	if p, ok := ls.Prompt.(Prompt); !ok || p.Sentence != "sent.es.0001" {
		t.Fatalf("unexpected sentence listen_choice prompt: %#v", ls.Prompt)
	}
	lw := ex[2]
	if lw.Type != "listen_word_bank" || lw.Prompt != nil || lw.Sentence != "sent.es.0001" {
		t.Fatalf("unexpected listen_word_bank: %+v", lw)
	}
	if want := []string{"El", "pan", "es", "bueno."}; !reflect.DeepEqual(lw.Tokens, want) {
		t.Fatalf("listen_word_bank tokens = %v, want %v", lw.Tokens, want)
	}
	if want := []string{"El pan es bueno.", "El pan está bueno."}; !reflect.DeepEqual(lw.Accepted, want) {
		t.Fatalf("listen_word_bank accepted = %v, want %v", lw.Accepted, want)
	}
	if !hasWarning(lw.Warnings, Warning{Answer: "pan es bueno.", Message: `Missing "El".`, Count: 1}) {
		t.Fatalf("listen_word_bank warnings missing missing-word warning: %+v", lw.Warnings)
	}
	d := ex[3]
	if d.Type != "dictation" || d.Prompt != nil || d.Sentence != "sent.es.0001" {
		t.Fatalf("unexpected dictation: %+v", d)
	}
	if want := []string{"El pan es bueno."}; !reflect.DeepEqual(d.Accepted, want) {
		t.Fatalf("dictation accepted = %v, want %v", d.Accepted, want)
	}
	if !hasWarning(d.Warnings, Warning{Answer: "El pan bueno.", Message: `Missing "es".`, Count: 1}) {
		t.Fatalf("dictation warnings missing missing-word warning: %+v", d.Warnings)
	}
}

func TestCompileSpanishA1Listening(t *testing.T) {
	c, err := Compile("../../examples/es-a1")
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	for _, lx := range c.Lexemes {
		if lx.Audio == "" {
			t.Fatalf("lexeme %q has no audio", lx.ID)
		}
	}
	for _, sn := range c.Sentences {
		if sn.Audio == "" {
			t.Fatalf("sentence %q has no audio", sn.ID)
		}
	}
	counts := map[string]int{}
	for _, u := range c.Units {
		for _, l := range u.Lessons {
			for _, e := range l.Exercises {
				counts[e.Type]++
			}
		}
	}
	if counts["listen_choice"] < 250 || counts["listen_word_bank"] < 50 || counts["dictation"] < 50 {
		t.Fatalf("listening exercise counts too low: %v", counts)
	}
}

func hasWarning(list []Warning, want Warning) bool {
	for _, w := range list {
		if w == want {
			return true
		}
	}
	return false
}

func TestBuildWarnings(t *testing.T) {
	tests := []struct {
		name          string
		accepted      []string
		normalization Normalization
		wantEmpty     bool
		wantPresent   []Warning
		wantAbsent    []Warning
	}{
		{
			name:     "missing word",
			accepted: []string{"El pan es bueno."},
			wantPresent: []Warning{
				{Answer: "pan es bueno.", Message: `Missing "El".`, Count: 1},
				{Answer: "El pan bueno.", Message: `Missing "es".`, Count: 1},
				{Answer: "El pan es", Message: `Missing "bueno".`, Count: 1},
			},
		},
		{
			name:     "word order",
			accepted: []string{"La casa es grande."},
			wantPresent: []Warning{
				{Answer: "casa La es grande.", Message: "Check the word order.", Count: 1},
			},
		},
		{
			name:     "missing accents",
			accepted: []string{"El pan está bueno."},
			wantPresent: []Warning{
				{Answer: "El pan esta bueno.", Message: "Check the accents.", Count: 1},
			},
		},
		{
			name:     "accepted variants are skipped",
			accepted: []string{"El pan es bueno.", "El pan está bueno."},
			wantPresent: []Warning{
				{Answer: "El pan bueno.", Message: `Missing "es".`, Count: 1},
			},
		},
		{
			name:          "diacritics accepted",
			accepted:      []string{"El pan está bueno."},
			normalization: Normalization{AcceptMissingDiacritics: true},
			wantAbsent: []Warning{
				{Answer: "El pan esta bueno.", Message: "Check the accents.", Count: 1},
			},
		},
		{
			name:      "single word",
			accepted:  []string{"bueno"},
			wantEmpty: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildWarnings(tt.accepted, tt.normalization)
			if tt.wantEmpty != (len(got) == 0) {
				t.Fatalf("warnings len = %d, wantEmpty = %v: %+v", len(got), tt.wantEmpty, got)
			}
			for _, w := range tt.wantPresent {
				if !hasWarning(got, w) {
					t.Fatalf("warnings missing %+v: %+v", w, got)
				}
			}
			for _, w := range tt.wantAbsent {
				if hasWarning(got, w) {
					t.Fatalf("warnings should not contain %+v: %+v", w, got)
				}
			}
			acceptedKeys := map[string]bool{}
			for _, a := range tt.accepted {
				acceptedKeys[normalizeAnswer(a, tt.normalization.AcceptMissingDiacritics)] = true
			}
			seen := map[string]bool{}
			for _, w := range got {
				key := normalizeAnswer(w.Answer, tt.normalization.AcceptMissingDiacritics)
				if key == "" {
					t.Fatalf("warning has empty normalized answer: %+v", w)
				}
				if acceptedKeys[key] {
					t.Fatalf("warning answer %q is accepted: %+v", w.Answer, w)
				}
				if seen[key] {
					t.Fatalf("duplicate warning for %q: %+v", key, got)
				}
				seen[key] = true
				if w.Count != 1 {
					t.Fatalf("warning count = %d, want 1: %+v", w.Count, w)
				}
			}
		})
	}
}

func TestNormalizesToNFC(t *testing.T) {
	files := baseCourse()
	files["content/lexemes.yaml"] = strings.Replace(files["content/lexemes.yaml"], "text: pan", "text: cafe\u0301", 1)
	dir := writeCourse(t, files)
	c, err := Compile(dir)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if got, want := c.Lexemes[0].Text, "caf\u00e9"; got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
}

func TestCompileErrors(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(map[string]string)
		wantErr string
	}{
		{
			name: "wrong format",
			mutate: func(f map[string]string) {
				f["course.yaml"] = strings.Replace(f["course.yaml"], "format: 1", "format: 2", 1)
			},
			wantErr: "format must be 1",
		},
		{
			name: "invalid course id",
			mutate: func(f map[string]string) {
				f["course.yaml"] = strings.Replace(f["course.yaml"], "id: es-from-en", "id: ES-from-en", 1)
			},
			wantErr: "invalid id",
		},
		{
			name: "invalid target tag",
			mutate: func(f map[string]string) {
				f["course.yaml"] = strings.Replace(f["course.yaml"], "target: es", "target: not a tag", 1)
			},
			wantErr: "BCP 47",
		},
		{
			name: "target equals base",
			mutate: func(f map[string]string) {
				f["course.yaml"] = strings.Replace(f["course.yaml"], "base: en", "base: es", 1)
			},
			wantErr: "must differ",
		},
		{
			name: "bad version",
			mutate: func(f map[string]string) {
				f["course.yaml"] = strings.Replace(f["course.yaml"], "version: 0.1.0", "version: 1.0", 1)
			},
			wantErr: "semantic version",
		},
		{
			name: "missing license",
			mutate: func(f map[string]string) {
				f["course.yaml"] = strings.Replace(f["course.yaml"], "license: CC-BY-SA-4.0\n", "", 1)
			},
			wantErr: "license is required",
		},
		{
			name: "unknown yaml field",
			mutate: func(f map[string]string) {
				f["course.yaml"] += "unit: typo\n"
			},
			wantErr: "not found",
		},
		{
			name: "missing lexeme translations",
			mutate: func(f map[string]string) {
				f["content/lexemes.yaml"] = strings.Replace(f["content/lexemes.yaml"], "translations: [bread]", "translations: []", 1)
			},
			wantErr: "at least one translation",
		},
		{
			name: "duplicate lexeme id",
			mutate: func(f map[string]string) {
				f["content/lexemes.yaml"] += "  - id: lex.es.pan\n    text: pan\n    translations: [bread]\n"
			},
			wantErr: "duplicate id",
		},
		{
			name: "sentence unknown lexeme",
			mutate: func(f map[string]string) {
				f["content/sentences.yaml"] = strings.Replace(f["content/sentences.yaml"], "translations: [The bread is good.]", "translations: [The bread is good.]\n    lexemes: [lex.es.missing]", 1)
			},
			wantErr: "unknown lexeme",
		},
		{
			name: "missing audio asset",
			mutate: func(f map[string]string) {
				f["content/lexemes.yaml"] = strings.Replace(f["content/lexemes.yaml"], "text: pan", "text: pan\n    audio: audio/es/pan.opus", 1)
			},
			wantErr: "not found under assets/",
		},
		{
			name: "unit file name common is reserved",
			mutate: func(f map[string]string) {
				f["units/common.yaml"] = f["units/a.yaml"]
				f["course.yaml"] = strings.Replace(f["course.yaml"], "  - units/a.yaml", "  - units/a.yaml\n  - units/common.yaml", 1)
			},
			wantErr: "reserved for the common audio pack",
		},
		{
			name: "unit path traversal",
			mutate: func(f map[string]string) {
				f["course.yaml"] = strings.Replace(f["course.yaml"], "units/a.yaml", "../units/a.yaml", 1)
			},
			wantErr: "leaves the course directory",
		},
		{
			name: "unit bundle path collision",
			mutate: func(f map[string]string) {
				f["other/a.yaml"] = f["units/a.yaml"]
				f["course.yaml"] = strings.Replace(f["course.yaml"], "  - units/a.yaml", "  - units/a.yaml\n  - other/a.yaml", 1)
			},
			wantErr: "collides",
		},
		{
			name: "guidebook missing",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "title: Unit one", "title: Unit one\nguidebook: guidebook/missing.md", 1)
			},
			wantErr: "guidebook",
		},
		{
			name: "guidebook path traversal",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "title: Unit one", "title: Unit one\nguidebook: ../outside.md", 1)
			},
			wantErr: "leaves the course directory",
		},
		{
			name: "guidebook must be markdown",
			mutate: func(f map[string]string) {
				f["notes.txt"] = "hello"
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "title: Unit one", "title: Unit one\nguidebook: notes.txt", 1)
			},
			wantErr: "must be a .md file",
		},
		{
			name: "duplicate lesson id",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "  - id: es-from-en/u1/l1\n    title: Lesson one", "  - id: es-from-en/u1/l1\n    title: Lesson one\n    exercises:\n      - type: match_pairs\n        lexemes: [lex.es.pan, lex.es.casa]\n  - id: es-from-en/u1/l1\n    title: Lesson again", 1)
			},
			wantErr: "duplicate lesson id",
		},
		{
			name: "lesson introduces unknown id",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "introduces: [lex.es.pan, sent.es.0001]", "introduces: [lex.es.missing]", 1)
			},
			wantErr: "unknown id",
		},
		{
			name: "unknown exercise type",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "type: match_pairs", "type: essay", 1)
			},
			wantErr: "unknown exercise type",
		},
		{
			name: "multiple choice answer not in choices",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "answer: bread", "answer: milk", 1)
			},
			wantErr: "not one of the choices",
		},
		{
			name: "multiple choice extra field",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "choices: [bread, water]", "choices: [bread, water]\n        sentence: sent.es.0001", 1)
			},
			wantErr: "only accepts prompt, choices, answer, explanation",
		},
		{
			name: "multiple choice prompt with two refs",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "prompt: { lexeme: lex.es.pan }", "prompt: { lexeme: lex.es.pan, sentence: sent.es.0001 }", 1)
			},
			wantErr: "exactly one of text, lexeme, sentence",
		},
		{
			name: "translate unknown sentence",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "sentence: sent.es.0001\n        direction: base_to_target", "sentence: sent.es.9999\n        direction: base_to_target", 1)
			},
			wantErr: "unknown sentence",
		},
		{
			name: "translate bad direction",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "direction: base_to_target", "direction: sideways", 1)
			},
			wantErr: "direction must be",
		},
		{
			name: "word bank needs two words",
			mutate: func(f map[string]string) {
				f["content/sentences.yaml"] = strings.Replace(f["content/sentences.yaml"], "text: El pan es bueno.", "text: Hola.", 1)
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "type: fill_blank\n        sentence: sent.es.0001\n        answer: bueno", "type: fill_blank\n        sentence: sent.es.0001\n        answer: Hola", 1)
			},
			wantErr: "at least two words",
		},
		{
			name: "fill blank answer missing from sentence",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "answer: bueno", "answer: malo", 1)
			},
			wantErr: "does not appear in sentence",
		},
		{
			name: "match pairs duplicate base word",
			mutate: func(f map[string]string) {
				f["content/lexemes.yaml"] = strings.Replace(f["content/lexemes.yaml"], "translations: [house]", "translations: [bread]", 1)
			},
			wantErr: "base word \"bread\" appears twice",
		},
		{
			name: "match pairs needs two lexemes",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "lexemes: [lex.es.pan, lex.es.casa]", "lexemes: [lex.es.pan]", 1)
			},
			wantErr: "at least two lexemes",
		},
		{
			name: "listen choice rejects text prompt",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "type: multiple_choice\n        prompt: { lexeme: lex.es.pan }", "type: listen_choice\n        prompt: { text: bread }", 1)
			},
			wantErr: "reference an audio lexeme or sentence",
		},
		{
			name: "listen choice lexeme needs audio",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "type: multiple_choice", "type: listen_choice", 1)
			},
			wantErr: `lexeme "lex.es.pan" has no audio`,
		},
		{
			name: "listen choice sentence needs audio",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "type: translate\n        sentence: sent.es.0001\n        direction: base_to_target", "type: listen_choice\n        prompt: { sentence: sent.es.0001 }\n        choices: [bread, water]\n        answer: bread", 1)
			},
			wantErr: `sentence "sent.es.0001" has no audio`,
		},
		{
			name: "listen word bank needs audio",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "type: word_bank", "type: listen_word_bank", 1)
			},
			wantErr: `sentence "sent.es.0001" has no audio`,
		},
		{
			name: "dictation needs audio",
			mutate: func(f map[string]string) {
				f["units/a.yaml"] = strings.Replace(f["units/a.yaml"], "type: word_bank", "type: dictation", 1)
			},
			wantErr: `sentence "sent.es.0001" has no audio`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := baseCourse()
			tt.mutate(files)
			dir := writeCourse(t, files)
			_, err := Compile(dir)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func baseCourse() map[string]string {
	return map[string]string{
		"course.yaml": `format: 1
id: es-from-en
name: Spanish
target: es
base: en
license: CC-BY-SA-4.0
version: 0.1.0
units:
  - units/a.yaml
`,
		"content/lexemes.yaml": `lexemes:
  - id: lex.es.pan
    text: pan
    translations: [bread]
  - id: lex.es.casa
    text: casa
    translations: [house]
`,
		"content/sentences.yaml": `sentences:
  - id: sent.es.0001
    text: El pan es bueno.
    translations: [The bread is good.]
`,
		"units/a.yaml": `id: es-from-en/u1
title: Unit one
lessons:
  - id: es-from-en/u1/l1
    title: Lesson one
    introduces: [lex.es.pan, sent.es.0001]
    exercises:
      - type: multiple_choice
        prompt: { lexeme: lex.es.pan }
        choices: [bread, water]
        answer: bread
      - type: translate
        sentence: sent.es.0001
        direction: base_to_target
      - type: word_bank
        sentence: sent.es.0001
      - type: fill_blank
        sentence: sent.es.0001
        answer: bueno
      - type: match_pairs
        lexemes: [lex.es.pan, lex.es.casa]
`,
	}
}

func writeCourse(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
