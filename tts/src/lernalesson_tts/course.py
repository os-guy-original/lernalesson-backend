import hashlib
import json
import re
from dataclasses import dataclass
from pathlib import Path

import yaml

from .models import KOKORO_MODEL_SHA256, KOKORO_VOICES_SHA256

RECIPE_VERSION = "1"
OPUS_BITRATE = "32k"
TARGET_RMS_DBFS = -20.0
PEAK_CEILING_DBFS = -2.0


@dataclass(frozen=True)
class Item:
    kind: str
    id: str
    text: str
    audio: str


def asset_key(target: str, text: str, voice: str, speed: float, lang: str) -> str:
    recipe = {
        "version": RECIPE_VERSION,
        "model_sha256": KOKORO_MODEL_SHA256,
        "voices_sha256": KOKORO_VOICES_SHA256,
        "target": target,
        "text": text,
        "voice": voice,
        "speed": speed,
        "lang": lang,
        "codec": "opus",
        "bitrate": OPUS_BITRATE,
        "rms_dbfs": TARGET_RMS_DBFS,
        "peak_ceiling_dbfs": PEAK_CEILING_DBFS,
    }
    payload = json.dumps(recipe, ensure_ascii=False, sort_keys=True, separators=(",", ":"))
    digest = hashlib.sha256(payload.encode("utf-8")).hexdigest()[:16]
    return f"audio/{target}/{digest}.opus"


def load_items(course_dir: Path) -> tuple[dict, list[Item], list[Item]]:
    course = yaml.safe_load((course_dir / "course.yaml").read_text(encoding="utf-8"))
    target = course.get("target")
    if not isinstance(target, str) or not target:
        raise ValueError("course.yaml: target is required")

    def read_items(rel: str, key: str, kind: str) -> list[Item]:
        data = yaml.safe_load((course_dir / rel).read_text(encoding="utf-8"))
        out = []
        for entry in data[key]:
            item_id = entry["id"]
            text = entry.get("text", "").strip()
            if not text:
                raise ValueError(f"{rel}: {item_id} has no text")
            out.append(Item(kind=kind, id=item_id, text=text, audio=entry.get("audio", "")))
        return out

    lexemes = read_items("content/lexemes.yaml", "lexemes", "lexemes")
    sentences = read_items("content/sentences.yaml", "sentences", "sentences")
    return course, lexemes, sentences


_AUDIO_LINE = re.compile(r"^  audio:\s*")


def set_audio_fields(
    text: str,
    item_key: str,
    audio_by_id: dict[str, str],
    rel: str = "course file",
) -> str:
    lines = text.splitlines(keepends=True)
    out: list[str] = []
    block: list[str] = []
    current_id: str | None = None

    def flush() -> None:
        nonlocal block, current_id
        if current_id is None:
            out.extend(block)
            block = []
            return
        if current_id not in audio_by_id:
            raise ValueError(f"{rel}: {current_id} is missing from the audio map")
        filtered = [line for line in block if not _AUDIO_LINE.match(line)]
        if filtered and not filtered[-1].endswith("\n"):
            filtered[-1] += "\n"
        insert_at = len(filtered)
        while insert_at > 0 and filtered[insert_at - 1].strip() == "":
            insert_at -= 1
        filtered.insert(insert_at, f"  audio: {audio_by_id[current_id]}\n")
        out.extend(filtered)
        block = []

    for line in lines:
        match = re.match(r"^- id: (.+?)\s*$", line)
        if match:
            flush()
            current_id = match.group(1)
            block = [line]
        else:
            block.append(line)
    flush()

    result = "".join(out)
    data = yaml.safe_load(result)[item_key]
    got = {entry["id"]: entry.get("audio") for entry in data}
    if got != audio_by_id:
        raise ValueError(f"{rel}: updated audio fields do not match the rendered items")
    return result
