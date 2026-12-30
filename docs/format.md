# LernaLesson format

Version 1. A course is authored as YAML files and compiled by `lernactl build` into a `.lern` bundle. The bundle is a ZIP archive with a fixed entry layout.

## Source layout

```
course/
  course.yaml
  content/lexemes.yaml
  content/sentences.yaml
  units/<name>.yaml
  guidebook/<name>.md
  assets/<path>
```

All text fields are normalized to Unicode NFC and trimmed of outer whitespace. Unknown YAML fields are rejected. Paths are relative to the course directory, use forward slashes, and must not leave the course directory.

IDs match `[a-z0-9]+([._/-][a-z0-9]+)*`. Lexeme, sentence, unit, and lesson IDs must each be unique across the whole course.

### course.yaml

| Field | Required | Description |
|---|---|---|
| `format` | yes | Must be `1` |
| `id` | yes | Course ID, for example `es-from-en` |
| `name` | yes | Display name |
| `description` | no | Short description |
| `target` | yes | Target language as a BCP 47 tag |
| `base` | yes | Language of the translations as a BCP 47 tag, must differ from `target` |
| `license` | yes | License identifier, for example `CC-BY-SA-4.0` |
| `version` | yes | Semantic version |
| `authors` | no | List of names |
| `normalization` | no | `acceptMissingDiacritics`, boolean, default `false` |
| `units` | yes | Ordered, non-empty list of unit YAML paths |

### content/lexemes.yaml

```yaml
lexemes:
  - id: lex.es.casa
    text: casa
    translations: [house, home]
    pos: noun
    gender: feminine
    notes: Optional note.
    audio: audio/es/casa.wav
```

`id`, `text`, and a non-empty `translations` list are required. `pos`, `gender`, `notes`, and `audio` are optional. `audio` is a path relative to `assets/` and the file must exist.

### content/sentences.yaml

```yaml
sentences:
  - id: sent.es.0001
    text: El pan es bueno.
    translations: [The bread is good.]
    audio: audio/es/0001.wav
    lexemes: [lex.es.pan, lex.es.bueno]
    notes: Optional note.
```

`id`, `text`, and a non-empty `translations` list are required. `audio` and `lexemes` are optional. Every entry in `lexemes` must be a known lexeme ID.

### units/<name>.yaml

File names use lowercase letters, digits, dots, dashes, or underscores. Each unit compiles to `content/units/<name>.json`, so two unit files cannot share the same base name.

```yaml
id: es-from-en/a1/u1-food
title: Food and drink
description: Optional description.
guidebook: guidebook/food.md
lessons:
  - id: es-from-en/a1/u1-food/l1
    title: At the table
    introduces: [lex.es.pan, sent.es.0001]
    exercises: []
```

`id`, `title`, and a non-empty `lessons` list are required. `guidebook` is an optional `.md` file path relative to the course root. `introduces` is an optional list of known lexeme or sentence IDs with no duplicates. Each lesson needs a `title` and a non-empty `exercises` list.

### Exercises

Every exercise needs `type` and accepts an optional `explanation`. Fields that belong to other types are rejected.

**multiple_choice**

| Field | Required | Notes |
|---|---|---|
| `prompt` | yes | Exactly one of `text`, `lexeme`, `sentence` |
| `choices` | yes | At least two unique non-empty strings |
| `answer` | yes | Must be one of `choices` |

Compiled fields: `prompt` object, `choices`, `answer`.

**translate**

| Field | Required | Notes |
|---|---|---|
| `sentence` | yes | Known sentence ID |
| `direction` | yes | `base_to_target` or `target_to_base` |
| `accepted` | no | Extra accepted answers |

Compiled fields: `prompt`, `sentence`, `direction`, `accepted`. For `base_to_target` the prompt is the first base translation and `accepted` starts with the target text. For `target_to_base` the prompt is the target text and `accepted` starts with all base translations. Extra answers are appended and duplicates removed.

**word_bank**

| Field | Required | Notes |
|---|---|---|
| `sentence` | yes | Known sentence ID with at least two whitespace separated words |
| `accepted` | no | Extra accepted answers |

Compiled fields: `prompt` (first base translation), `sentence`, `tokens` (whitespace split target text), `accepted` (starts with target text).

**fill_blank**

| Field | Required | Notes |
|---|---|---|
| `sentence` | yes | Known sentence ID without an existing `___` marker |
| `answer` | yes | Must occur in the target text |
| `choices` | no | If set, at least two unique strings including `answer` |
| `accepted` | no | Extra accepted answers |

Compiled fields: `text` (first occurrence of `answer` replaced by `___`), `sentence`, `answer`, `choices`, `accepted` (starts with `answer`).

**match_pairs**

| Field | Required | Notes |
|---|---|---|
| `lexemes` | yes | At least two distinct known lexeme IDs |

Compiled fields: `pairs`, each `{target, base}` where target is the lexeme text and base is its first translation. Target words and base words must be unique within the exercise.

## Bundle layout

A `.lern` file is a ZIP archive. Entries appear in this order:

1. `manifest.json` (stored)
2. `index.json` (stored)
3. `content/lexemes.jsonl` (deflated)
4. `content/sentences.jsonl` (deflated)
5. `content/units/<name>.json` for each unit in course order (deflated)
6. `content/<guidebook path>` for each guidebook (deflated)
7. `assets/<path>` for each file under `assets/` (stored)

All entries use the timestamp 1980-01-01 00:00:00 UTC and carry sizes and CRC32 in their local headers. The same source always produces the same bytes.

### manifest.json

| Field | Description |
|---|---|
| `format` | `1` |
| `id`, `name`, `description`, `target`, `base`, `license`, `version`, `authors` | Course metadata |
| `normalization` | `{ "acceptMissingDiacritics": bool }` |

### index.json

```json
{
  "format": 1,
  "entries": [
    {
      "path": "content/lexemes.jsonl",
      "sha256": "d3834ea939475433a6dafc376634da03aee8a91852cd392d36e82d0bc62dc40b",
      "size": 468,
      "compressedSize": 176,
      "method": "deflate"
    }
  ],
  "units": {
    "es-from-en/a1/u1-food": "content/units/a1-u1-food.json"
  }
}
```

`entries` describes every entry except `manifest.json` and `index.json`, in archive order. `sha256` is the hash of the uncompressed bytes. `size` is the uncompressed length. `compressedSize` is the number of bytes stored in the archive. `method` is `deflate` or `store`. `units` maps each unit ID to its entry path.

Compiled unit JSON refers to its guidebook by bundle path. Lexeme and sentence audio values are bundle paths such as `assets/audio/es/casa.wav`.

### Content files

`content/lexemes.jsonl` and `content/sentences.jsonl` hold one JSON object per line in source order. Unit files hold one JSON object per unit with its lessons and compiled exercises.

## Answer checking

Clients compare a learner answer against the exercise `accepted` list (or `choices` / `answer` for choice exercises) after normalization:

1. Normalize to Unicode NFC.
2. Ignore letter case.
3. Trim outer whitespace and collapse repeated whitespace.
4. Ignore leading `¿` and `¡` and trailing `.`, `!`, and `?`.
5. If `normalization.acceptMissingDiacritics` is true, strip diacritics from both sides before comparing.

The answer is correct when it matches any accepted entry.
