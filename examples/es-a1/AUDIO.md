# Audio

The files under `assets/audio/es/` are generated speech for the lexemes and sentences in this course. Every item has an `audio` key of the form `audio/es/<hash>.opus`, where the hash covers the item text and the voice recipe. Identical text shares one file: the noun and adverb entries for `mañana` use the same asset.

## Voice and model

- Voice: `ef_dora`, Spanish, speed 1.0
- Speech language: `es`
- Engine: `kokoro-onnx` 0.7.0, MIT license
- Model: Kokoro-82M v1.0 ONNX, Apache-2.0 license
- Voices: `voices-v1.0.bin` from the kokoro-onnx model files v1.1 release, Apache-2.0 license
- Model SHA-256: `beb0d1848dee9a49da392cc3df26958d46cfa35d321edf434f52949153f0df3a`
- Voices SHA-256: `bca610b8308e8d99f32e6fe4197e7ec01679264efed0cac9140fe9c29f1fbf7d`
- Phonemizer: espeak-ng through `espeakng-loader` and `phonemizer`, GPL-3.0 build dependency
- Encoder: ffmpeg with `libopus`
- Format: mono Opus, 32 kbit/s, 24 kHz input samples
- Level: -20 dBFS RMS target with a -2 dBFS sample peak ceiling

The course has 297 lexemes and 465 sentences, rendered into 761 audio files.

## Generation

```sh
cd tts
uv sync --locked
uv run lernalesson-tts ../examples/es-a1
```

The model and voice files are not stored in this repository. The tool downloads them into `~/.cache/lernalesson-tts` and verifies their SHA-256 hashes before rendering. See `tts/README.md` for options and provenance details.

The generated audio is distributed with this course under AGPL-3.0-only.
