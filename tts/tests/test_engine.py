from lernalesson_tts.engine import speech_text


def test_spanish_letter_y_is_spoken_as_ye():
    assert speech_text("Y", "es") == "ye"
    assert speech_text("Y es la primera letra de yo.", "es") == "Ye es la primera letra de yo."
    assert speech_text("Bien, gracias. ¿Y tú?", "es") == "Bien, gracias. ¿Y tú?"
    assert speech_text("Y", "en") == "Y"
