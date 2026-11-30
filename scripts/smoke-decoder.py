"""Smoke-test a packaged decoder directly on its target OS using a PCM fixture."""
from pathlib import Path
import subprocess
import sys
import tempfile
import wave


def main(exe):
    with tempfile.TemporaryDirectory() as tmp:
        wav = Path(tmp) / "歌曲 01.wav"
        with wave.open(str(wav), "wb") as f:
            f.setparams((1, 2, 24000, 0, "NONE", "not compressed"))
            f.writeframes(b"\x00\x10\x00\xf0" * 12000)
        data = subprocess.check_output([exe, "-v", "error", "-i", str(wav), "-ar", "48000",
                                        "-ac", "2", "-f", "s16le", "pipe:1"])
        if len(data) != 48000 * 2 * 2 or not any(data):
            raise SystemExit("Packaged decoder produced invalid PCM output.")
    print("Verified bundled decoder on", sys.platform)


if __name__ == "__main__":
    main(sys.argv[1])
