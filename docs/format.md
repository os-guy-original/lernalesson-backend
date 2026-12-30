# LernaLesson format

Version 1. A course is authored as YAML files and compiled by `lernactl build` into a `.lern` content bundle plus `.lernpack` audio packs. The content bundle is a small ZIP archive with text and metadata only. Media is split into separate packs so learners download audio per unit instead of the whole course upfront.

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
    audio: audio/es/casa.opus
```

`id`, `text`, and a non-empty `translations` list are required. `pos`, `gender`, `notes`, and `audio` are optional. `audio` is an asset key, a path relative to `assets/`, and the file must exist.

### content/sentences.yaml

```yaml
sentences:
  - id: sent.es.0001
    text: El pan es bueno.
    translations: [The bread is good.]
    audio: audio/es/0001.opus
    lexemes: [lex.es.pan, lex.es.bueno]
    notes: Optional note.
```

`id`, `text`, and a non-empty `translations` list are required. `audio` and `lexemes` are optional. `audio` is an asset key relative to `assets/`. Every entry in `lexemes` must be a known lexeme ID.

### units/<name>.yaml

File names use lowercase letters, digits, dots, dashes, or underscores. Each unit compiles to `content/units/<name>.json`, so two unit files cannot share the same base name. The file name `common` is reserved for the shared audio pack.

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

Every exercise needs `type` and accepts an optional `explanation`. Fields that belong to other types are rejected. Listening exercises require the referenced lexeme or sentence to have an `audio` asset.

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

Compiled fields: `prompt`, `sentence`, `direction`, `accepted`, `warnings`. For `base_to_target` the prompt is the first base translation and `accepted` starts with the target text. For `target_to_base` the prompt is the target text and `accepted` starts with all base translations. Extra answers are appended and duplicates removed. `warnings` is generated automatically.

**word_bank**

| Field | Required | Notes |
|---|---|---|
| `sentence` | yes | Known sentence ID with at least two whitespace separated words |
| `accepted` | no | Extra accepted answers |

Compiled fields: `prompt` (first base translation), `sentence`, `tokens` (whitespace split target text), `accepted` (starts with target text), `warnings` (generated automatically).

**fill_blank**

| Field | Required | Notes |
|---|---|---|
| `sentence` | yes | Known sentence ID without an existing `___` marker |
| `answer` | yes | Must occur in the target text |
| `choices` | no | If set, at least two unique strings including `answer` |
| `accepted` | no | Extra accepted answers |

Compiled fields: `text` (first occurrence of `answer` replaced by `___`), `sentence`, `answer`, `choices`, `accepted` (starts with `answer`), `warnings` (generated automatically).

**match_pairs**

| Field | Required | Notes |
|---|---|---|
| `lexemes` | yes | At least two distinct known lexeme IDs |

Compiled fields: `pairs`, each `{target, base}` where target is the lexeme text and base is its first translation. Target words and base words must be unique within the exercise.

**listen_choice**

| Field | Required | Notes |
|---|---|---|
| `prompt` | yes | Exactly one of `lexeme`, `sentence`; the referenced item must have `audio` |
| `choices` | yes | At least two unique non-empty strings |
| `answer` | yes | Must be one of `choices` |

Compiled fields: `prompt` object, `choices`, `answer`. The client plays the prompt audio instead of showing written prompt text.

**listen_word_bank**

| Field | Required | Notes |
|---|---|---|
| `sentence` | yes | Known sentence ID with `audio` and at least two whitespace separated words |
| `accepted` | no | Extra accepted answers |

Compiled fields: `sentence`, `tokens` (whitespace split target text), `accepted` (starts with target text), `warnings` (generated automatically). The client plays the sentence audio as the prompt and does not show a written translation.

**dictation**

| Field | Required | Notes |
|---|---|---|
| `sentence` | yes | Known sentence ID with `audio` |
| `accepted` | no | Extra accepted answers |

Compiled fields: `sentence`, `accepted` (starts with target text), `warnings` (generated automatically). The learner writes the target text heard in the sentence audio.

### Automatic warnings

Free-text exercises generate a `warnings` list from each accepted answer, so authors do not write near misses by hand. A warning answer is added only when its normalized form is not already accepted and has not already been generated:

- Remove one whitespace separated word from an accepted answer with at least two words: `Missing "<word>".`
- Swap two adjacent words in an accepted answer with at least two words: `Check the word order.`
- Strip diacritics from an accepted answer that contains them: `Check the accents.` This entry is skipped when `acceptMissingDiacritics` is true.

Each warning is `{ "answer": "...", "message": "...", "count": 1 }`, where `answer` is the near-miss string, `message` is a short hint, and `count` is the number of warnings the answer counts as, defaulting to 1. Entries are ordered by accepted answer, then removals left to right, adjacent swaps left to right, and diacritics. The compiler omits `warnings` when no near miss is generated.

## Build outputs

`lernactl build <course-dir> -o <out>/course.lern` writes:

- `<out>/course.lern`: the content bundle
- `<out>/packs/<pack-id>.lernpack`: one archive per audio pack

`index.json` lists each pack as `packs/<pack-id>.lernpack`, a path relative to the `.lern` file URL. Serving the bundle and the `packs/` directory side by side is enough, whether on GitHub Releases, GitHub Pages, or any static host.

### Content bundle

A `.lern` file is a ZIP archive. Entries appear in this order:

1. `manifest.json` (stored)
2. `index.json` (stored)
3. `content/lexemes.jsonl` (deflated)
4. `content/sentences.jsonl` (deflated)
5. `content/units/<name>.json` for each unit in course order (deflated)
6. `content/<guidebook path>` for each guidebook (deflated)

All entries use the timestamp 1980-01-01 00:00:00 UTC and carry sizes and CRC32 in their local headers. No binary media is stored in the content bundle. The same source always produces the same bytes for the content bundle and every pack.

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
      "sha256": "ecd6a9874a2aa248bc1ec682a88792d961edf4122946afeb82898bd9e7cbc9ff",
      "size": 450,
      "compressedSize": 172,
      "method": "deflate"
    }
  ],
  "units": {
    "es-from-en/a1/u1-food": "content/units/a1-u1-food.json"
  },
  "packs": [
    {
      "id": "a1-u1-food",
      "path": "packs/a1-u1-food.lernpack",
      "sha256": "c272f36d2124bcec3ecf2069106637fd3e2741147dd2544ebaefab56f37a8294",
      "size": 2965,
      "assets": 4
    }
  ],
  "assets": {
    "audio/es/casa.opus": {
      "sha256": "cd2686f382e75d59a1a21120b98275f33cb3433ed19ee2201479608cb4efe66f",
      "size": 227,
      "pack": "a1-u1-food",
      "codec": "opus",
      "durationMs": 150
    }
  }
}
```

- `entries` describes every content entry except `manifest.json` and `index.json`, in archive order. `sha256` is the hash of the uncompressed bytes, `size` is the uncompressed length, `compressedSize` is the number of bytes stored in the archive, and `method` is `deflate` or `store`.
- `units` maps each unit ID to its entry path.
- `packs` lists each generated pack in build order. `id` is the pack ID, `path` is relative to the bundle URL, `sha256` and `size` describe the whole `.lernpack` file, and `assets` is the number of asset keys in the pack.
- `assets` contains every file under `assets/`, keyed by its path relative to `assets/`. `sha256` and `size` describe the raw file. `pack` is a pack ID from `packs`. `codec` is the media format derived from the file extension when known. `durationMs` is the duration in milliseconds for recognized audio formats when known. Both metadata fields are omitted when unknown.

Compiled unit JSON refers to its guidebook by bundle path. Lexeme and sentence `audio` values are asset keys such as `audio/es/casa.opus`, matching keys under `assets` in `index.json`.

### Content files

`content/lexemes.jsonl` and `content/sentences.jsonl` hold one JSON object per line in source order. Unit files hold one JSON object per unit with its lessons and compiled exercises.

### Audio packs

A `.lernpack` file is a ZIP archive with stored entries in this order:

1. `pack.json` (stored)
2. `blobs/<sha256><ext>` for each unique blob, sorted by entry name (stored)

Media is already compressed, so blobs are stored without deflate. Entries use the same 1980-01-01 00:00:00 UTC timestamp as the content bundle. When several asset keys in one pack have identical bytes and extension, the pack stores one blob and each asset points to it.

`pack.json`:

```json
{
  "format": 1,
  "id": "a1-u1-food",
  "assets": [
    {
      "path": "audio/es/casa.opus",
      "sha256": "cd2686f382e75d59a1a21120b98275f33cb3433ed19ee2201479608cb4efe66f",
      "size": 227,
      "entry": "blobs/cd2686f382e75d59a1a21120b98275f33cb3433ed19ee2201479608cb4efe66f.opus"
    }
  ]
}
```

`assets` is sorted by `path`. `path`, `sha256`, and `size` match the asset table in the content bundle index. `entry` is the blob path inside the pack. `<ext>` is the lowercased extension of the asset key, or empty when the key has none.

Pack assignment rules:

- An asset referenced as `audio` by an item listed in a lesson's `introduces` goes into the pack of the first unit, in course order, that introduces that item.
- An asset is placed in at most one pack, even when several items reference it.
- All other assets, including files not referenced by any item and audio of items never introduced, go into the `common` pack.
- A unit pack is emitted only when the unit receives at least one asset. The `common` pack is emitted only when it receives at least one asset.
- Pack order in `index.json` and in build output follows unit order, with `common` last.

### Client lookup

To play an item, a client reads the item's `audio` key, looks up that key in `index.json` under `assets`, takes the asset's `pack`, finds that pack in `packs`, resolves the pack `path` against the `.lern` URL, and reads the asset's `entry` from the pack's `pack.json`. Clients download a whole pack before reading its blobs, cache packs by pack `sha256`, and cache decoded files by asset `sha256`.

## Answer checking

Clients compare a learner answer against the exercise `accepted` list (or `choices` / `answer` for choice exercises) after normalization:

1. Normalize to Unicode NFC.
2. Ignore letter case.
3. Trim outer whitespace and collapse repeated whitespace.
4. Ignore leading `¿` and `¡` and trailing `.`, `!`, and `?`.
5. If `normalization.acceptMissingDiacritics` is true, strip diacritics from both sides before comparing.

The answer is correct when it matches any accepted entry. Otherwise, compare it with each warning `answer` using the same normalization rules. A match is a near miss: show the warning `message` and apply `count` warning units, defaulting to 1. A warning match is not a correct answer.
