package course

type sourceCourse struct {
	Format        int                  `yaml:"format"`
	ID            string               `yaml:"id"`
	Name          string               `yaml:"name"`
	Description   string               `yaml:"description"`
	Target        string               `yaml:"target"`
	Base          string               `yaml:"base"`
	License       string               `yaml:"license"`
	Version       string               `yaml:"version"`
	Authors       []string             `yaml:"authors"`
	Normalization *sourceNormalization `yaml:"normalization"`
	Units         []string             `yaml:"units"`
}

type sourceNormalization struct {
	AcceptMissingDiacritics bool `yaml:"acceptMissingDiacritics"`
}

type sourceLexemeFile struct {
	Lexemes []sourceLexeme `yaml:"lexemes"`
}

type sourceLexeme struct {
	ID           string   `yaml:"id"`
	Text         string   `yaml:"text"`
	Translations []string `yaml:"translations"`
	POS          string   `yaml:"pos"`
	Gender       string   `yaml:"gender"`
	Notes        string   `yaml:"notes"`
	Audio        string   `yaml:"audio"`
}

type sourceSentenceFile struct {
	Sentences []sourceSentence `yaml:"sentences"`
}

type sourceSentence struct {
	ID           string   `yaml:"id"`
	Text         string   `yaml:"text"`
	Translations []string `yaml:"translations"`
	Audio        string   `yaml:"audio"`
	Lexemes      []string `yaml:"lexemes"`
	Notes        string   `yaml:"notes"`
}

type sourceUnit struct {
	ID          string         `yaml:"id"`
	Title       string         `yaml:"title"`
	Description string         `yaml:"description"`
	Guidebook   string         `yaml:"guidebook"`
	Lessons     []sourceLesson `yaml:"lessons"`
}

type sourceLesson struct {
	ID         string           `yaml:"id"`
	Title      string           `yaml:"title"`
	Introduces []string         `yaml:"introduces"`
	Exercises  []sourceExercise `yaml:"exercises"`
}

type sourceExercise struct {
	Type        string        `yaml:"type"`
	Prompt      *sourcePrompt `yaml:"prompt"`
	Choices     []string      `yaml:"choices"`
	Answer      string        `yaml:"answer"`
	Sentence    string        `yaml:"sentence"`
	Direction   string        `yaml:"direction"`
	Accepted    []string      `yaml:"accepted"`
	Lexemes     []string      `yaml:"lexemes"`
	Explanation string        `yaml:"explanation"`
}

type sourcePrompt struct {
	Text     string `yaml:"text"`
	Lexeme   string `yaml:"lexeme"`
	Sentence string `yaml:"sentence"`
}
