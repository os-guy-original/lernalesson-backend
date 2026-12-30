import subprocess

import numpy as np

from .course import OPUS_BITRATE, PEAK_CEILING_DBFS, TARGET_RMS_DBFS


def normalize_samples(
    samples: np.ndarray,
    target_rms_dbfs: float = TARGET_RMS_DBFS,
    peak_ceiling_dbfs: float = PEAK_CEILING_DBFS,
) -> np.ndarray:
    x = np.asarray(samples, dtype=np.float32)
    if x.size == 0:
        return x
    x = x - float(np.mean(x))
    rms = float(np.sqrt(np.mean(x * x)))
    peak = float(np.max(np.abs(x)))
    if rms <= 1e-8 or peak <= 1e-8:
        return x
    target_rms = 10.0 ** (target_rms_dbfs / 20.0)
    peak_ceiling = 10.0 ** (peak_ceiling_dbfs / 20.0)
    gain = min(target_rms / rms, peak_ceiling / peak)
    return x * gain


def encode_opus(
    samples: np.ndarray,
    sample_rate: int,
    ffmpeg: str = "ffmpeg",
) -> bytes:
    normalized = normalize_samples(samples)
    pcm = (np.clip(normalized, -1.0, 1.0) * 32767.0).astype("<i2").tobytes()
    command = [
        ffmpeg,
        "-hide_banner",
        "-loglevel",
        "error",
        "-f",
        "s16le",
        "-ar",
        str(sample_rate),
        "-ac",
        "1",
        "-i",
        "pipe:0",
        "-c:a",
        "libopus",
        "-b:a",
        OPUS_BITRATE,
        "-vbr",
        "on",
        "-application",
        "voip",
        "-ar",
        "24000",
        "-ac",
        "1",
        "-map_metadata",
        "-1",
        "-fflags",
        "+bitexact",
        "-f",
        "ogg",
        "pipe:1",
    ]
    proc = subprocess.run(command, input=pcm, capture_output=True, check=False)
    if proc.returncode != 0:
        message = proc.stderr.decode("utf-8", errors="replace").strip()
        raise RuntimeError(f"ffmpeg failed ({proc.returncode}): {message}")
    if not proc.stdout.startswith(b"OggS"):
        raise RuntimeError("ffmpeg did not produce an Ogg Opus stream")
    return proc.stdout
