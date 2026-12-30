from lernalesson_tts.course import asset_key, set_audio_fields


def test_asset_key_is_stable_and_voice_specific():
    a = asset_key("es", "hola", "ef_dora", 1.0, "es")
    b = asset_key("es", "hola", "ef_dora", 1.0, "es")
    assert a == b
    assert a.startswith("audio/es/") and a.endswith(".opus")
    assert a != asset_key("es", "hola", "em_alex", 1.0, "es")
    assert a != asset_key("es", "hola", "ef_dora", 0.9, "es")
    assert a != asset_key("es", "adiós", "ef_dora", 1.0, "es")


def test_set_audio_fields_preserves_layout_and_is_idempotent():
    source = """lexemes:
- id: lex.es.hola
  text: hola
  translations:
  - hello
  pos: phrase
- id: lex.es.casa
  text: casa
  translations:
  - house
  lexemes:
  - lex.es.hola
"""
    audio = {
        "lex.es.hola": "audio/es/aaaa.opus",
        "lex.es.casa": "audio/es/bbbb.opus",
    }
    updated = set_audio_fields(source, "lexemes", audio, "content/lexemes.yaml")
    assert "  audio: audio/es/aaaa.opus\n" in updated
    assert "  audio: audio/es/bbbb.opus\n" in updated
    assert updated.startswith("lexemes:\n- id: lex.es.hola\n")
    assert "- id: lex.es.casa\n" in updated
    again = set_audio_fields(updated, "lexemes", audio, "content/lexemes.yaml")
    assert again == updated


def test_set_audio_fields_replaces_existing_audio():
    source = """sentences:
- id: sent.es.0001
  text: Hola.
  translations:
  - Hello.
  audio: audio/es/old.opus
"""
    updated = set_audio_fields(
        source,
        "sentences",
        {"sent.es.0001": "audio/es/new.opus"},
        "content/sentences.yaml",
    )
    assert "old.opus" not in updated
    assert updated.count("  audio: audio/es/new.opus\n") == 1
