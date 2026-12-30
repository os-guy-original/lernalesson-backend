import argparse
import os
import sys
import tempfile
from pathlib import Path

from .audio import encode_opus
from .course import asset_key, load_items, set_audio_fields
from .engine import KokoroEngine
from .models import ensure_models

DEFAULT_VOICE = "ef_dora"


def default_model_dir() -> Path:
    override = os.environ.get("LERNALESSON_TTS_MODELS")
    if override:
        return Path(override)
    return Path.home() / ".cache" / "lernalesson-tts"


def parse_args(argv: list[str] | None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        prog="lernalesson-tts",
        description="Render course lexeme and sentence audio and update the YAML audio fields.",
    )
    parser.add_argument("course_dir", type=Path)
    parser.add_argument("--voice", default=DEFAULT_VOICE)
    parser.add_argument("--speed", type=float, default=1.0)
    parser.add_argument("--lang", default=None, help="Speech language code (defaults to course target).")
    parser.add_argument("--model-dir", type=Path, default=default_model_dir())
    parser.add_argument("--ffmpeg", default="ffmpeg")
    parser.add_argument("--force", action="store_true", help="Render audio even when the asset already exists.")
    parser.add_argument("--prune", action="store_true", help="Delete unreferenced .opus files for the target language.")
    return parser.parse_args(argv)


def render_course(
    course_dir: Path,
    *,
    voice: str,
    speed: float,
    lang: str | None,
    model_dir: Path,
    ffmpeg: str,
    force: bool,
    prune: bool,
) -> None:
    course, lexemes, sentences = load_items(course_dir)
    target = course["target"]
    speech_lang = lang or target
    assets_dir = course_dir / "assets"
    all_items = lexemes + sentences

    keys: dict[str, str] = {}
    for item in all_items:
        keys[item.id] = asset_key(target, item.text, voice, speed, speech_lang)

    pending: dict[str, tuple[str, str]] = {}
    for item in all_items:
        asset = keys[item.id]
        path = assets_dir / asset
        if not force and path.exists():
            continue
        pending.setdefault(asset, (item.text, item.id))

    print(
        f"items: {len(all_items)}, unique assets: {len(set(keys.values()))}, "
        f"to render: {len(pending)}",
        file=sys.stderr,
    )

    if pending:
        model_path, voices_path = ensure_models(model_dir)
        engine = KokoroEngine(model_path, voices_path, voice, speech_lang, speed)
        for index, (asset, (text, item_id)) in enumerate(pending.items(), start=1):
            samples, sample_rate = engine.synthesize(text)
            data = encode_opus(samples, sample_rate, ffmpeg)
            dest = assets_dir / asset
            dest.parent.mkdir(parents=True, exist_ok=True)
            fd, tmp_name = tempfile.mkstemp(dir=dest.parent, prefix=".tmp-", suffix=".opus")
            try:
                with os.fdopen(fd, "wb") as handle:
                    handle.write(data)
                os.chmod(tmp_name, 0o644)
                os.replace(tmp_name, dest)
            finally:
                if os.path.exists(tmp_name):
                    os.unlink(tmp_name)
            if index % 25 == 0 or index == len(pending):
                print(f"rendered {index}/{len(pending)}", file=sys.stderr)

    for rel, kind, items, yaml_key in [
        ("content/lexemes.yaml", "lexemes", lexemes, "lexemes"),
        ("content/sentences.yaml", "sentences", sentences, "sentences"),
    ]:
        path = course_dir / rel
        original = path.read_text(encoding="utf-8")
        audio_by_id = {item.id: keys[item.id] for item in items}
        updated = set_audio_fields(original, yaml_key, audio_by_id, rel)
        if updated != original:
            path.write_text(updated, encoding="utf-8")

    if prune:
        keep = {Path(asset).name for asset in keys.values()}
        audio_dir = assets_dir / "audio" / target
        if audio_dir.is_dir():
            removed = 0
            for path in sorted(audio_dir.glob("*.opus")):
                if path.name not in keep:
                    path.unlink()
                    removed += 1
            if removed:
                print(f"pruned {removed} unreferenced audio files", file=sys.stderr)


def main(argv: list[str] | None = None) -> None:
    args = parse_args(argv)
    try:
        render_course(
            args.course_dir,
            voice=args.voice,
            speed=args.speed,
            lang=args.lang,
            model_dir=args.model_dir,
            ffmpeg=args.ffmpeg,
            force=args.force,
            prune=args.prune,
        )
    except (OSError, ValueError, RuntimeError) as err:
        print(f"error: {err}", file=sys.stderr)
        sys.exit(1)
