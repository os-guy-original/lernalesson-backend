# LernaLesson TTS

Build-time audio renderer for LernaLesson courses. It reads `content/lexemes.yaml` and `content/sentences.yaml`, synthesizes one Opus asset per unique text, and writes the resulting asset keys into each item's `audio` field. Rendering is cached by asset filename, so rerunning the command skips items whose audio already exists.

## Requirements

- Python 3.12 to 3.14
- `uv`
- `ffmpeg` built with `libopus`

```sh
cd tts
uv sync
uv run lernalesson-tts ../examples/es-a1
```

The first render downloads the Kokoro ONNX model and voice file into `~/.cache/lernalesson-tts`, or into the directory set by `LERNALESSON_TTS_MODELS` or `--model-dir`. Downloads are checked against pinned SHA-256 hashes.

## Options

- `--voice`: Kokoro voice name. The default is `ef_dora`. Spanish voices are `ef_dora`, `em_alex`, and `em_santa`.
- `--speed`: speech speed from 0.5 to 2.0, default 1.0.
- `--lang`: espeak-ng language code, defaulting to the course `target` tag.
- `--force`: render again even when the asset file exists.
- `--prune`: remove unreferenced `.opus` files under `assets/audio/<target>/`.

## Output

Each item gets an asset key of the form `audio/<target>/<hash>.opus`. The hash covers the text, voice, speed, language, model files, and encoding settings, so identical text shares one asset and a different voice produces a different key. Audio is mono Opus at 32 kbit/s, encoded from 24 kHz samples. Clips are normalized to -20 dBFS RMS with a -2 dBFS peak ceiling.

For Spanish, the standalone letter `Y` and the sentence `Y es la primera letra de yo.` are spoken with the letter name `ye` so they are not read as the conjunction `y`.

The command updates only the `audio:` lines in the two content YAML files and preserves the rest of each file.

## Provenance

- Engine library: `kokoro-onnx` 0.7.0, MIT license
- Model: Kokoro-82M v1.0 ONNX, Apache-2.0 license
- Voices: `voices-v1.0.bin` from the kokoro-onnx model files v1.1 release, Apache-2.0 license
- Phonemizer: espeak-ng through `espeakng-loader` and `phonemizer`, GPL-3.0 build dependency
- Encoder: ffmpeg with `libopus`

The model and voice files are not stored in this repository. Rendered audio is distributed with the course; see the course `AUDIO.md` and `NOTICE.md`.

## Tests

```sh
cd tts
uv run pytest
```
