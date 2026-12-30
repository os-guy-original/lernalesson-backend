import hashlib
import sys
import urllib.request
from pathlib import Path

KOKORO_MODEL = "kokoro-v1.0.onnx"
KOKORO_VOICES = "voices-v1.0.bin"
KOKORO_MODEL_URL = (
    "https://github.com/thewh1teagle/kokoro-onnx/releases/download/"
    "model-files-v1.1/kokoro-v1.0.onnx"
)
KOKORO_VOICES_URL = (
    "https://github.com/thewh1teagle/kokoro-onnx/releases/download/"
    "model-files-v1.1/voices-v1.0.bin"
)
KOKORO_MODEL_SHA256 = "beb0d1848dee9a49da392cc3df26958d46cfa35d321edf434f52949153f0df3a"
KOKORO_VOICES_SHA256 = "bca610b8308e8d99f32e6fe4197e7ec01679264efed0cac9140fe9c29f1fbf7d"


class ModelError(RuntimeError):
    pass


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def _download(url: str, dest: Path) -> None:
    tmp = dest.with_name(dest.name + ".part")
    print(f"downloading {url} to {dest}", file=sys.stderr)
    request = urllib.request.Request(url, headers={"User-Agent": "lernalesson-tts"})
    try:
        with urllib.request.urlopen(request) as response, tmp.open("wb") as handle:
            while True:
                chunk = response.read(1024 * 1024)
                if not chunk:
                    break
                handle.write(chunk)
        tmp.replace(dest)
    finally:
        if tmp.exists():
            tmp.unlink()


def ensure_models(model_dir: Path) -> tuple[Path, Path]:
    model_dir.mkdir(parents=True, exist_ok=True)
    files = [
        (model_dir / KOKORO_MODEL, KOKORO_MODEL_URL, KOKORO_MODEL_SHA256),
        (model_dir / KOKORO_VOICES, KOKORO_VOICES_URL, KOKORO_VOICES_SHA256),
    ]
    for path, url, expected in files:
        if not path.exists():
            _download(url, path)
        actual = sha256_file(path)
        if actual != expected:
            raise ModelError(
                f"{path} has sha256 {actual}, expected {expected}; "
                "remove the file to download it again"
            )
    return files[0][0], files[1][0]
