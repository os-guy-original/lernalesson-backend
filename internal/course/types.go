package course

const Format = 1

// Compiled is a fully validated course ready to be packed into a bundle.
type Compiled struct {
	Manifest   Manifest
	Lexemes    []Lexeme
	Sentences  []Sentence
	Units      []Unit
	Guidebooks []File
	Assets     []Asset
}

// File is a file that goes into the bundle at Path.
type File struct {
	Path    string
	Content []byte
}

// Asset is a file from assets/ addressed by its path relative to that directory.
type Asset struct {
	Path    string
	Content []byte
}

type Manifest struct {
	Format        int           `json:"format"`
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Description   string        `json:"description,omitempty"`
	Target        string        `json:"target"`
	Base          string        `json:"base"`
	License       string        `json:"license"`
	Version       string        `json:"version"`
	Authors       []string      `json:"authors,omitempty"`
	Normalization Normalization `json:"normalization"`
}

type Normalization struct {
	AcceptMissingDiacritics bool `json:"acceptMissingDiacritics"`
}

type Lexeme struct {
	ID           string   `json:"id"`
	Text         string   `json:"text"`
	Translations []string `json:"translations"`
	POS          string   `json:"pos,omitempty"`
	Gender       string   `json:"gender,omitempty"`
	Notes        string   `json:"notes,omitempty"`
	Audio        string   `json:"audio,omitempty"`
}

type Sentence struct {
	ID           string   `json:"id"`
	Text         string   `json:"text"`
	Translations []string `json:"translations"`
	Audio        string   `json:"audio,omitempty"`
	Lexemes      []string `json:"lexemes,omitempty"`
	Notes        string   `json:"notes,omitempty"`
}

type Unit struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Guidebook   string   `json:"guidebook,omitempty"`
	Lessons     []Lesson `json:"lessons"`
	BundlePath  string   `json:"-"`
}

type Lesson struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Introduces []string   `json:"introduces,omitempty"`
	Exercises  []Exercise `json:"exercises"`
}

type Exercise struct {
	Type        string    `json:"type"`
	Prompt      any       `json:"prompt,omitempty"`
	Choices     []string  `json:"choices,omitempty"`
	Answer      string    `json:"answer,omitempty"`
	Sentence    string    `json:"sentence,omitempty"`
	Direction   string    `json:"direction,omitempty"`
	Tokens      []string  `json:"tokens,omitempty"`
	Accepted    []string  `json:"accepted,omitempty"`
	Warnings    []Warning `json:"warnings,omitempty"`
	Text        string    `json:"text,omitempty"`
	Pairs       []Pair    `json:"pairs,omitempty"`
	Explanation string    `json:"explanation,omitempty"`
}

type Warning struct {
	Answer  string `json:"answer"`
	Message string `json:"message"`
	Count   int    `json:"count"`
}

type Prompt struct {
	Text     string `json:"text,omitempty"`
	Lexeme   string `json:"lexeme,omitempty"`
	Sentence string `json:"sentence,omitempty"`
}

type Pair struct {
	Target string `json:"target"`
	Base   string `json:"base"`
}
