import shutil

import numpy as np
import pytest

from lernalesson_tts.audio import encode_opus, normalize_samples


def test_normalize_samples_reaches_target_rms_and_peak_ceiling():
    t = np.arange(24000, dtype=np.float32) / 24000
    quiet = 0.05 * np.sin(2 * np.pi * 220 * t)
    out = normalize_samples(quiet)
    rms_db = 20 * np.log10(np.sqrt(np.mean(out * out)))
    peak_db = 20 * np.log10(np.max(np.abs(out)))
    assert rms_db == pytest.approx(-20.0, abs=0.05)
    assert peak_db <= -2.0 + 1e-4

    spiky = quiet.copy()
    spiky[100] = 5.0
    limited = normalize_samples(spiky)
    assert 20 * np.log10(np.max(np.abs(limited))) == pytest.approx(-2.0, abs=1e-4)


@pytest.mark.skipif(shutil.which("ffmpeg") is None, reason="ffmpeg is not installed")
def test_encode_opus_produces_deterministic_ogg_opus():
    rate = 24000
    t = np.arange(rate, dtype=np.float32) / rate
    samples = 0.1 * np.sin(2 * np.pi * 440 * t)
    first = encode_opus(samples, rate)
    second = encode_opus(samples, rate)
    assert first == second
    assert first.startswith(b"OggS")
    assert b"OpusHead" in first
    assert b"OpusTags" in first
