#!/usr/bin/env python3
from pathlib import Path
from PIL import Image


ROOT = Path(__file__).resolve().parents[1]
SOURCE = ROOT / "assets" / "voicepaste_icon_imagegen_source.png"
RES = ROOT / "android-app" / "app" / "src" / "main" / "res"

SIZES = {
    "mipmap-mdpi": 48,
    "mipmap-hdpi": 72,
    "mipmap-xhdpi": 96,
    "mipmap-xxhdpi": 144,
    "mipmap-xxxhdpi": 192,
}


def make_base_icon() -> Image.Image:
    image = Image.open(SOURCE).convert("RGBA")
    w, h = image.size

    # Crop into the generated blue tile so launcher edges are blue and never show
    # the dark preview background or a white border.
    margin = int(min(w, h) * 0.058)
    cropped = image.crop((margin, margin, w - margin, h - margin))
    return cropped.resize((1024, 1024), Image.Resampling.LANCZOS)


def main() -> None:
    icon = make_base_icon()

    drawable = RES / "drawable-nodpi"
    drawable.mkdir(parents=True, exist_ok=True)
    icon.save(drawable / "ic_launcher_voicepaste.png")

    for dirname, size in SIZES.items():
        out_dir = RES / dirname
        out_dir.mkdir(parents=True, exist_ok=True)
        resized = icon.resize((size, size), Image.Resampling.LANCZOS)
        resized.save(out_dir / "ic_launcher.png")
        resized.save(out_dir / "ic_launcher_round.png")


if __name__ == "__main__":
    main()
