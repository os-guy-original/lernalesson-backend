from pathlib import Path

import numpy as np


def speech_text(text: str, lang: str) -> str:
    if lang.split("-")[0].lower() == "es":
        if text == "Y":
            return "ye"
        if text.startswith("Y es la primera letra"):
            return "Ye" + text[1:]
    return text


class KokoroEngine:
    def __init__(
        self,
        model_path: Path,
        voices_path: Path,
        voice: str,
        lang: str,
        speed: float,
    ) -> None:
        from kokoro_onnx import Kokoro

        if not 0.5 <= speed <= 2.0:
            raise ValueError(f"speed must be between 0.5 and 2.0, got {speed}")
        self.kokoro = Kokoro(str(model_path), str(voices_path))
        available = sorted(self.kokoro.voices.files)
        if voice not in available:
            raise ValueError(f"unknown voice {voice!r}; available: {', '.join(available)}")
        self.voice = voice
        self.lang = lang
        self.speed = speed

    def synthesize(self, text: str) -> tuple[np.ndarray, int]:
        samples, sample_rate = self.kokoro.create(
            speech_text(text, self.lang),
            voice=self.voice,
            speed=self.speed,
            lang=self.lang,
        )
        return samples, sample_rate
