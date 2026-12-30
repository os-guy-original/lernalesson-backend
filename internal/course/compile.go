package course

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v4"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

var (
	idPattern       = regexp.MustCompile(`^[a-z0-9]+([._/-][a-z0-9]+)*$`)
	versionPattern  = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)
	unitNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)
)

// Compile loads a course directory, validates it, and returns the compiled form.
func Compile(dir string) (*Compiled, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", dir)
	}

	var sc sourceCourse
	if err := readYAML(dir, "course.yaml", &sc); err != nil {
		return nil, err
	}
	manifest, err := buildManifest(sc)
	if err != nil {
		return nil, err
	}

	assets, assetSet, err := loadAssets(dir)
	if err != nil {
		return nil, err
	}
	lexemes, lexemeIndex, err := loadLexemes(dir, assetSet)
	if err != nil {
		return nil, err
	}
	sentences, sentenceIndex, err := loadSentences(dir, lexemeIndex, assetSet)
	if err != nil {
		return nil, err
	}

	usedPaths := map[string]string{
		"manifest.json":           "bundle manifest",
		"index.json":              "bundle index",
		"content/lexemes.jsonl":   "built-in lexeme list",
		"content/sentences.jsonl": "built-in sentence list",
	}
	units, guidebooks, err := loadUnits(dir, sc, lexemeIndex, sentenceIndex, usedPaths, manifest.Normalization)
	if err != nil {
		return nil, err
	}

	return &Compiled{
		Manifest:   manifest,
		Lexemes:    lexemes,
		Sentences:  sentences,
		Units:      units,
		Guidebooks: guidebooks,
		Assets:     assets,
	}, nil
}

func buildManifest(sc sourceCourse) (Manifest, error) {
	if sc.Format != Format {
		return Manifest{}, fmt.Errorf("course.yaml: format must be %d, got %d", Format, sc.Format)
	}
	id := cleanText(sc.ID)
	if !idPattern.MatchString(id) {
		return Manifest{}, fmt.Errorf("course.yaml: invalid id %q", sc.ID)
	}
	name := cleanText(sc.Name)
	if name == "" {
		return Manifest{}, errors.New("course.yaml: name is required")
	}
	target := cleanText(sc.Target)
	if _, err := language.Parse(target); err != nil {
		return Manifest{}, fmt.Errorf("course.yaml: target %q is not a valid BCP 47 tag: %v", sc.Target, err)
	}
	base := cleanText(sc.Base)
	if _, err := language.Parse(base); err != nil {
		return Manifest{}, fmt.Errorf("course.yaml: base %q is not a valid BCP 47 tag: %v", sc.Base, err)
	}
	if target == base {
		return Manifest{}, errors.New("course.yaml: target and base languages must differ")
	}
	license := cleanText(sc.License)
	if license == "" {
		return Manifest{}, errors.New("course.yaml: license is required")
	}
	version := cleanText(sc.Version)
	if !versionPattern.MatchString(version) {
		return Manifest{}, fmt.Errorf("course.yaml: version %q is not a semantic version", sc.Version)
	}
	if len(sc.Units) == 0 {
		return Manifest{}, errors.New("course.yaml: at least one unit is required")
	}

	var authors []string
	for i, a := range sc.Authors {
		v := cleanText(a)
		if v == "" {
			return Manifest{}, fmt.Errorf("course.yaml: authors[%d] is empty", i)
		}
		authors = append(authors, v)
	}

	m := Manifest{
		Format:      Format,
		ID:          id,
		Name:        name,
		Description: cleanText(sc.Description),
		Target:      target,
		Base:        base,
		License:     license,
		Version:     version,
		Authors:     authors,
	}
	if sc.Normalization != nil {
		m.Normalization.AcceptMissingDiacritics = sc.Normalization.AcceptMissingDiacritics
	}
	return m, nil
}

func loadLexemes(dir string, assets map[string]bool) ([]Lexeme, map[string]Lexeme, error) {
	var f sourceLexemeFile
	if err := readYAML(dir, "content/lexemes.yaml", &f); err != nil {
		return nil, nil, err
	}
	lexemes := make([]Lexeme, 0, len(f.Lexemes))
	index := make(map[string]Lexeme, len(f.Lexemes))
	for i, sl := range f.Lexemes {
		where := fmt.Sprintf("content/lexemes.yaml: lexemes[%d]", i)
		id := cleanText(sl.ID)
		if !idPattern.MatchString(id) {
			return nil, nil, fmt.Errorf("%s: invalid id %q", where, sl.ID)
		}
		if _, dup := index[id]; dup {
			return nil, nil, fmt.Errorf("%s: duplicate id %q", where, id)
		}
		where = fmt.Sprintf("content/lexemes.yaml: %s", id)
		text := cleanText(sl.Text)
		if text == "" {
			return nil, nil, fmt.Errorf("%s: text is required", where)
		}
		translations, err := cleanTranslations(sl.Translations)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", where, err)
		}
		audio, err := cleanAudioRef(sl.Audio, assets)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", where, err)
		}
		lx := Lexeme{
			ID:           id,
			Text:         text,
			Translations: translations,
			POS:          cleanText(sl.POS),
			Gender:       cleanText(sl.Gender),
			Notes:        cleanText(sl.Notes),
			Audio:        audio,
		}
		lexemes = append(lexemes, lx)
		index[id] = lx
	}
	return lexemes, index, nil
}

func loadSentences(dir string, lexemes map[string]Lexeme, assets map[string]bool) ([]Sentence, map[string]Sentence, error) {
	var f sourceSentenceFile
	if err := readYAML(dir, "content/sentences.yaml", &f); err != nil {
		return nil, nil, err
	}
	sentences := make([]Sentence, 0, len(f.Sentences))
	index := make(map[string]Sentence, len(f.Sentences))
	for i, ss := range f.Sentences {
		where := fmt.Sprintf("content/sentences.yaml: sentences[%d]", i)
		id := cleanText(ss.ID)
		if !idPattern.MatchString(id) {
			return nil, nil, fmt.Errorf("%s: invalid id %q", where, ss.ID)
		}
		if _, dup := index[id]; dup {
			return nil, nil, fmt.Errorf("%s: duplicate id %q", where, id)
		}
		where = fmt.Sprintf("content/sentences.yaml: %s", id)
		text := cleanText(ss.Text)
		if text == "" {
			return nil, nil, fmt.Errorf("%s: text is required", where)
		}
		translations, err := cleanTranslations(ss.Translations)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", where, err)
		}
		audio, err := cleanAudioRef(ss.Audio, assets)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", where, err)
		}
		refs, err := cleanLexemeRefs(ss.Lexemes, lexemes)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", where, err)
		}
		sn := Sentence{
			ID:           id,
			Text:         text,
			Translations: translations,
			Audio:        audio,
			Lexemes:      refs,
			Notes:        cleanText(ss.Notes),
		}
		sentences = append(sentences, sn)
		index[id] = sn
	}
	return sentences, index, nil
}

func loadUnits(dir string, sc sourceCourse, lexemes map[string]Lexeme, sentences map[string]Sentence, usedPaths map[string]string, normalization Normalization) ([]Unit, []File, error) {
	units := make([]Unit, 0, len(sc.Units))
	var guidebooks []File
	unitIDs := map[string]bool{}
	lessonIDs := map[string]bool{}

	for i, rawRel := range sc.Units {
		rel, err := cleanRel(strings.TrimSpace(rawRel))
		if err != nil {
			return nil, nil, fmt.Errorf("course.yaml: units[%d]: %w", i, err)
		}
		ext := path.Ext(rel)
		if ext != ".yaml" && ext != ".yml" {
			return nil, nil, fmt.Errorf("course.yaml: units[%d]: %q must be a .yaml file", i, rel)
		}
		stem := strings.TrimSuffix(path.Base(rel), ext)
		if !unitNamePattern.MatchString(stem) {
			return nil, nil, fmt.Errorf("course.yaml: units[%d]: file name %q must use lowercase letters, digits, dots, dashes, or underscores", i, path.Base(rel))
		}
		bundlePath := "content/units/" + stem + ".json"
		if owner, taken := usedPaths[bundlePath]; taken {
			return nil, nil, fmt.Errorf("course.yaml: units[%d]: bundle path %q collides with %s", i, bundlePath, owner)
		}
		if stem == "common" {
			return nil, nil, fmt.Errorf("course.yaml: units[%d]: file name %q is reserved for the common audio pack", i, path.Base(rel))
		}
		usedPaths[bundlePath] = "unit " + rel

		var su sourceUnit
		if err := readYAML(dir, rel, &su); err != nil {
			return nil, nil, err
		}
		unitID := cleanText(su.ID)
		if !idPattern.MatchString(unitID) {
			return nil, nil, fmt.Errorf("%s: invalid id %q", rel, su.ID)
		}
		if unitIDs[unitID] {
			return nil, nil, fmt.Errorf("%s: duplicate unit id %q", rel, unitID)
		}
		unitIDs[unitID] = true
		title := cleanText(su.Title)
		if title == "" {
			return nil, nil, fmt.Errorf("%s: title is required", rel)
		}
		if len(su.Lessons) == 0 {
			return nil, nil, fmt.Errorf("%s: at least one lesson is required", rel)
		}

		unit := Unit{
			ID:          unitID,
			Title:       title,
			Description: cleanText(su.Description),
			BundlePath:  bundlePath,
		}

		if gb := cleanText(su.Guidebook); gb != "" {
			gbRel, err := cleanRel(gb)
			if err != nil {
				return nil, nil, fmt.Errorf("%s: guidebook: %w", rel, err)
			}
			if path.Ext(gbRel) != ".md" {
				return nil, nil, fmt.Errorf("%s: guidebook %q must be a .md file", rel, gbRel)
			}
			data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(gbRel)))
			if err != nil {
				return nil, nil, fmt.Errorf("%s: guidebook: %w", rel, err)
			}
			gbBundle := "content/" + gbRel
			if owner, taken := usedPaths[gbBundle]; taken {
				return nil, nil, fmt.Errorf("%s: guidebook bundle path %q collides with %s", rel, gbBundle, owner)
			}
			usedPaths[gbBundle] = "guidebook " + gbRel
			guidebooks = append(guidebooks, File{Path: gbBundle, Content: data})
			unit.Guidebook = gbBundle
		}

		for li, sl := range su.Lessons {
			where := fmt.Sprintf("%s: lessons[%d]", rel, li)
			lessonID := cleanText(sl.ID)
			if !idPattern.MatchString(lessonID) {
				return nil, nil, fmt.Errorf("%s: invalid id %q", where, sl.ID)
			}
			if lessonIDs[lessonID] {
				return nil, nil, fmt.Errorf("%s: duplicate lesson id %q", where, lessonID)
			}
			lessonIDs[lessonID] = true
			where = fmt.Sprintf("%s: %s", rel, lessonID)
			lessonTitle := cleanText(sl.Title)
			if lessonTitle == "" {
				return nil, nil, fmt.Errorf("%s: title is required", where)
			}
			if len(sl.Exercises) == 0 {
				return nil, nil, fmt.Errorf("%s: at least one exercise is required", where)
			}

			var introduces []string
			seenIntroduces := map[string]bool{}
			for _, raw := range sl.Introduces {
				id := cleanText(raw)
				_, isLexeme := lexemes[id]
				_, isSentence := sentences[id]
				if !isLexeme && !isSentence {
					return nil, nil, fmt.Errorf("%s: introduces: unknown id %q", where, id)
				}
				if seenIntroduces[id] {
					return nil, nil, fmt.Errorf("%s: introduces lists %q twice", where, id)
				}
				seenIntroduces[id] = true
				introduces = append(introduces, id)
			}

			lesson := Lesson{
				ID:         lessonID,
				Title:      lessonTitle,
				Introduces: introduces,
			}
			for ei, se := range sl.Exercises {
				ex, err := compileExercise(se, lexemes, sentences, normalization)
				if err != nil {
					return nil, nil, fmt.Errorf("%s: exercise %d: %w", where, ei+1, err)
				}
				lesson.Exercises = append(lesson.Exercises, ex)
			}
			unit.Lessons = append(unit.Lessons, lesson)
		}
		units = append(units, unit)
	}
	return units, guidebooks, nil
}

func loadAssets(dir string) ([]Asset, map[string]bool, error) {
	root := filepath.Join(dir, "assets")
	var assets []Asset
	set := map[string]bool{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && p == root {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("assets: %s is not a regular file", p)
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		assets = append(assets, Asset{Path: key, Content: data})
		set[key] = true
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return assets, set, nil
}

func readYAML(dir, rel string, out any) error {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%s: file is empty", rel)
		}
		return fmt.Errorf("%s: %w", rel, err)
	}
	return nil
}

func cleanRel(p string) (string, error) {
	if p == "" {
		return "", errors.New("path is empty")
	}
	if strings.Contains(p, "\\") {
		return "", fmt.Errorf("path %q must use forward slashes", p)
	}
	if path.IsAbs(p) {
		return "", fmt.Errorf("path %q must be relative", p)
	}
	clean := path.Clean(p)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("path %q leaves the course directory", p)
	}
	return clean, nil
}

func cleanAudioRef(p string, assets map[string]bool) (string, error) {
	v := cleanText(p)
	if v == "" {
		return "", nil
	}
	rel, err := cleanRel(v)
	if err != nil {
		return "", fmt.Errorf("audio: %w", err)
	}
	if !assets[rel] {
		return "", fmt.Errorf("audio asset %q not found under assets/", rel)
	}
	return rel, nil
}

func cleanTranslations(in []string) ([]string, error) {
	if len(in) == 0 {
		return nil, errors.New("at least one translation is required")
	}
	out := make([]string, 0, len(in))
	for i, t := range in {
		v := cleanText(t)
		if v == "" {
			return nil, fmt.Errorf("translations[%d] is empty", i)
		}
		out = append(out, v)
	}
	return out, nil
}

func cleanLexemeRefs(in []string, lexemes map[string]Lexeme) ([]string, error) {
	out := cleanList(in)
	seen := map[string]bool{}
	for _, id := range out {
		if _, ok := lexemes[id]; !ok {
			return nil, fmt.Errorf("unknown lexeme %q", id)
		}
		if seen[id] {
			return nil, fmt.Errorf("lexeme %q is listed twice", id)
		}
		seen[id] = true
	}
	return out, nil
}

func cleanList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		out = append(out, cleanText(s))
	}
	return out
}

func cleanText(s string) string {
	return strings.TrimSpace(norm.NFC.String(s))
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
