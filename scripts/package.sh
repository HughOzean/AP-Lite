#!/usr/bin/env bash
# Package on a Mac. Build matching decoders with scripts/build-decoder.sh first.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
target="${1:?mac | windows}"
version="$(cat VERSION)"
public_key="$(cat build/update-public-key.txt)"
if ! [[ "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
    echo "VERSION must contain a stable X.Y.Z version." >&2
    exit 1
fi
if ! [[ "$public_key" =~ ^[A-Za-z0-9+/]{43}=$ ]]; then
    echo "Expected a base64 Ed25519 public key in build/update-public-key.txt." >&2
    exit 1
fi
linker_flags="-s -w -X aplite/internal/update.Version=$version -X aplite/internal/update.PublicKey=$public_key"
export MACOSX_DEPLOYMENT_TARGET=13.0
export GOCACHE="${GOCACHE:-$root/.work/go-cache}"
mkdir -p dist .work
notices() {
    local dir="$1"
    mkdir -p "$dir"
    cp .work/ffsrc/COPYING.LGPLv2.1 "$dir/FFmpeg-LGPL-2.1.txt"
    cp scripts/build-decoder.sh "$dir/"
    cat > "$dir/FFmpeg.txt" <<'NOTICE'
AP Lite uses FFmpeg 8.1.2 as a separate command-line decoder under the LGPL 2.1 or later.
Unmodified source: https://ffmpeg.org/releases/ffmpeg-8.1.2.tar.xz
The corresponding source archive is also supplied alongside the app archives.
See build-decoder.sh for the exact configurations. The decoder can be replaced independently.
NOTICE
    local goos=darwin
    [[ "$target" != windows ]] || goos=windows
    GOOS="$goos" go list -deps -tags desktop,production -f '{{with .Module}}{{.Path}} {{.Dir}}{{end}}' . | sort -u | while read -r module moddir; do
        [[ -n "$module" ]] || continue
        [[ "$module" != aplite ]] || continue
        for name in LICENSE LICENCE LICENSE.txt LICENSE.md COPYING; do
            if [[ -f "$moddir/$name" ]]; then
                install -m 0644 "$moddir/$name" "$dir/${module//\//_}.txt"
                break
            fi
        done
    done
}
case "$target" in
    mac)
        app="dist/AP Lite.app/Contents"
        mkdir -p "$app/MacOS" "$app/Resources/bin"
        for arch in arm64 amd64; do
            cpu=$arch; [[ $arch != amd64 ]] || cpu=x86_64
            GOOS=darwin GOARCH="$arch" CGO_ENABLED=1 CC="clang -arch $cpu" \
                go build -trimpath -tags desktop,production -ldflags="$linker_flags" -o ".work/app-$arch" .
        done
        lipo -create .work/app-arm64 .work/app-amd64 -output "$app/MacOS/APLite"
        lipo -create .work/decoder-darwin-{arm64,amd64}/ffmpeg -output "$app/Resources/bin/ffmpeg"
        cp build/icons/APLite.icns "$app/Resources/iconfile.icns"
        sed -e 's/{{.Info.ProductName}}/AP Lite/g' -e 's/{{.OutputFilename}}/APLite/g' -e "s/{{.Info.ProductVersion}}/$version/g" build/darwin/Info.plist > "$app/Info.plist"
        notices "$app/Resources/Licenses"
        plutil -lint "$app/Info.plist"
        codesign --force --sign - "$app/Resources/bin/ffmpeg"
        codesign --force --sign - "dist/AP Lite.app"
        codesign --verify --deep --strict "dist/AP Lite.app"
        ditto -c -k --keepParent "dist/AP Lite.app" "dist/AP-Lite-macOS-universal.zip"
        ;;
    windows)
        win="dist/AP-Lite-Windows"
        mkdir -p "$win/bin"
        GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -tags desktop,production -ldflags="$linker_flags -H windowsgui" -o "$win/APLite.exe" .
        cp .work/decoder-windows-amd64/ffmpeg.exe "$win/bin/ffmpeg.exe"
        notices "$win/Licenses"
        (cd dist && /usr/bin/zip -q -r AP-Lite-Windows-x64.zip AP-Lite-Windows)
        ;;
    *) exit 2;;
esac
cp .work/ffmpeg-8.1.2.tar.xz dist/ffmpeg-8.1.2.tar.xz
