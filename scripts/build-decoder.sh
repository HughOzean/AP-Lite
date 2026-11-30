#!/usr/bin/env bash
# Build audio-only FFmpeg. Darwin targets require Xcode CLT; Windows uses Zig on macOS or Linux.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
target="${1:?darwin-arm64 | darwin-amd64 | windows-amd64}"
version=8.1.2
checksum=464beb5e7bf0c311e68b45ae2f04e9cc2af88851abb4082231742a74d97b524c
archive="$root/.work/ffmpeg-$version.tar.xz"
src="$root/.work/ffsrc"
out="$root/.work/decoder-$target"
mkdir -p "$out" "$src"
if [[ ! -f "$archive" ]]; then curl --fail --location "https://ffmpeg.org/releases/ffmpeg-$version.tar.xz" -o "$archive.part"; mv "$archive.part" "$archive"; fi
echo "$checksum  $archive" | shasum -a 256 -c -
if [[ ! -f "$src/configure" ]]; then tar xf "$archive" -C "$src" --strip-components=1; fi
cd "$out"
options=()
debug_flag=--disable-debug
case "$target" in
  darwin-arm64|darwin-amd64)
    arch=arm64
    [[ "$target" != "darwin-amd64" ]] || arch=x86_64
    options+=(--target-os=darwin --arch="$arch" --enable-cross-compile "--cc=clang -arch $arch -mmacosx-version-min=13.0")
    ;;
  windows-amd64)
    zig="${ZIG:-zig}"
    # Zig uses lld, which does not require the GNU ld stripped-PE workaround.
    debug_flag=--enable-debug=0
    export ZIG_GLOBAL_CACHE_DIR="${ZIG_GLOBAL_CACHE_DIR:-$root/.work/zig-cache}"
    options+=(--target-os=mingw32 --arch=x86_64 --enable-cross-compile "--cc=$zig cc -target x86_64-windows-gnu" "--ar=$zig ar" "--ranlib=$zig ranlib" --windres=false --disable-stripping --extra-ldflags=-s)
    ;;
  *) exit 2;;
esac
"$src/configure" "${options[@]}" --disable-everything --disable-autodetect --disable-programs \
  --disable-network --disable-doc "$debug_flag" --disable-asm --enable-small --enable-ffmpeg \
  --enable-protocol=file,pipe --enable-demuxer=wav,w64,mp3,flac,ogg,wsaud,asf,mov,aac,aiff \
  --enable-decoder=mp3float,mp3,mp2,flac,vorbis,opus,aac,alac,wmav1,wmav2,wmapro,wmalossless,wmavoice,ws_snd1,adpcm_ima_ws,adpcm_ima_wav,adpcm_ms,adpcm_ima_qt,pcm_u8,pcm_s8,pcm_s16le,pcm_s16be,pcm_s24le,pcm_s24be,pcm_s32le,pcm_s32be,pcm_s64le,pcm_s64be,pcm_f32le,pcm_f32be,pcm_f64le,pcm_f64be,pcm_alaw,pcm_mulaw \
  --enable-parser=mpegaudio,flac,vorbis,opus,aac --enable-filter=aresample --enable-encoder=pcm_s16le --enable-muxer=pcm_s16le
make -j"${JOBS:-6}" ffmpeg$( [[ "$target" != windows-* ]] || echo .exe )
