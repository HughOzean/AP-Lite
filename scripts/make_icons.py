"""Rebuild icon resources with Pillow and github.com/akavel/rsrc v0.10.2.

Run 'go install github.com/akavel/rsrc@v0.10.2', then
'python3 scripts/make_icons.py --rsrc /path/to/rsrc'.
"""

import argparse
from pathlib import Path
import subprocess
import tempfile

from PIL import Image, ImageDraw, ImageFilter, ImageOps

ROOT = Path(__file__).resolve().parents[1]


def artwork():
    size = (1024, 1024)
    tile = (92, 87, 932, 927)
    radius = 184
    mask = Image.new("L", size)
    ImageDraw.Draw(mask).rounded_rectangle(tile, radius=radius, fill=255)

    shadow = Image.new("L", size)
    ImageDraw.Draw(shadow).rounded_rectangle((96, 108, 928, 947), radius=radius, fill=104)
    icon = Image.new("RGBA", size)
    icon.putalpha(shadow.filter(ImageFilter.GaussianBlur(18)))

    # A graphite face and three amber meter bars echo the mark in the title bar.
    ramp = Image.linear_gradient("L").resize(size)
    face = ImageOps.colorize(ramp, "#464446", "#29282b").convert("RGBA")
    face.putalpha(mask)
    icon.alpha_composite(face)
    draw = ImageDraw.Draw(icon)
    draw.rounded_rectangle(tile, radius=radius, outline="#555255", width=4)
    bars = [(368, 225), (512, 423), (656, 310)]
    for center, height in bars:
        top = 507 - height // 2
        bounds = (center - 46, top, center + 46, top + height)
        draw.rounded_rectangle(bounds, radius=46, fill="#d69d77")
        draw.rounded_rectangle(bounds, radius=46, outline="#dfa985", width=3)
    return icon


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rsrc", default="rsrc")
    args = parser.parse_args()
    icon = artwork()
    icon.save(ROOT / "build/icons/APLite.icns")
    with tempfile.TemporaryDirectory() as directory:
        ico = Path(directory) / "APLite.ico"
        sizes = [(size, size) for size in (16, 20, 24, 32, 40, 48, 64, 128, 256)]
        icon.save(ico, sizes=sizes)
        subprocess.run([
            args.rsrc, "-arch", "amd64", "-ico", str(ico), "-manifest",
            str(ROOT / "build/windows/wails.exe.manifest"),
            "-o", str(ROOT / "aplite_windows_amd64.syso"),
        ], check=True)


if __name__ == "__main__":
    main()
