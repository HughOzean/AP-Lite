package audio

import (
	"bytes"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func fixture(t *testing.T, ext string, options ...string) string {
	t.Helper()
	// Fixtures are encoded with a full FFmpeg build. The distributed player
	// only needs decoding support, plus its raw PCM output encoder.
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("fixture generation requires FFmpeg in PATH")
	}
	path := filepath.Join(t.TempDir(), "歌曲 01."+ext)
	args := []string{"-v", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=1.5", "-metadata", "title=Song", "-metadata", "artist=Artist"}
	args = append(args, options...)
	cmd := exec.Command(ffmpeg, append(args, path)...)
	if output, err := cmd.CombinedOutput(); err != nil {
		if bytes.Contains(output, []byte("Unknown encoder")) || bytes.Contains(output, []byte("No such filter")) {
			t.Skipf("fixture encoder unavailable: %s", output)
		}
		t.Fatalf("fixture generation failed: %v: %s", err, output)
	}
	return path
}

func TestRequestedFormats(t *testing.T) {
	formats := map[string][]string{
		"wav": {"-c:a", "pcm_s16le"}, "mp3": {"-c:a", "libmp3lame"},
		"flac": {"-c:a", "flac"}, "ogg": {"-c:a", "vorbis", "-strict", "experimental", "-ac", "2"},
		"wma": {"-c:a", "wmav2"}, "aud": {"-c:a", "adpcm_ima_ws", "-f", "wsaud"},
	}
	for ext, args := range formats {
		t.Run(ext, func(t *testing.T) {
			path := fixture(t, ext, args...)
			meta, err := Probe(path)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(meta.Duration-1.5) > 0.12 {
				t.Fatalf("unexpected duration %v", meta)
			}
			if ext != "aud" && (meta.Title != "Song" || meta.Artist != "Artist") {
				t.Fatalf("tags missing: %+v", meta)
			}
			stream, err := decode(path, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer stream.close()
			data, err := io.ReadAll(stream)
			if err != nil {
				t.Fatal(err)
			}
			secs := float64(len(data)) / bytesPerSecond
			if math.Abs(secs-1.5) > 0.15 || len(bytes.Trim(data, "\x00")) == 0 {
				t.Fatalf("incorrect PCM output (%.3fs)", secs)
			}
		})
	}
}

func TestSeekAndDecodeFailure(t *testing.T) {
	path := fixture(t, "wav", "-c:a", "pcm_s16le")
	stream, err := decode(path, 1.0)
	if err != nil {
		t.Fatal(err)
	}
	n, err := io.Copy(io.Discard, stream)
	stream.close()
	if err != nil || math.Abs(float64(n)/bytesPerSecond-0.5) > 0.001 {
		t.Fatalf("seek produced %d bytes: %v", n, err)
	}
	broken := filepath.Join(t.TempDir(), "broken.wav")
	if err = os.WriteFile(broken, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Probe(broken); err == nil {
		t.Fatal("invalid file probed as playable")
	}
	stream, err = decode(broken, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.Copy(io.Discard, stream)
	stream.close()
	if err == nil {
		t.Fatal("decoder failure reported as normal EOF")
	}
}

// Opt in on a host with an audio endpoint. Volume is zero throughout.
func TestNativePlayback(t *testing.T) {
	if os.Getenv("APLITE_TEST_AUDIO_DEVICE") != "1" {
		t.Skip("requires native audio endpoint")
	}
	path := fixture(t, "wav", "-c:a", "pcm_s16le")
	engine := New()
	defer engine.Stop()
	engine.SetVolume(0)
	if err := engine.Play(path, 0); err != nil {
		t.Fatal(err)
	}
	waitFor := func(check func(State) bool) {
		t.Helper()
		deadline := time.Now().Add(4 * time.Second)
		for time.Now().Before(deadline) {
			state := engine.State()
			if state.Status == "error" {
				t.Fatal(state.Error)
			}
			if check(state) {
				return
			}
			time.Sleep(15 * time.Millisecond)
		}
		t.Fatalf("playback timeout: %+v", engine.State())
	}
	waitFor(func(s State) bool { return s.Position > 0.1 })
	engine.Pause()
	paused := engine.State()
	time.Sleep(150 * time.Millisecond)
	if paused.Status != "paused" || paused.Position != engine.State().Position {
		t.Fatalf("pause drift: %+v", engine.State())
	}
	engine.Resume()
	waitFor(func(s State) bool { return s.Position > paused.Position+0.1 })
	if err := engine.Play(path, 0.7); err != nil {
		t.Fatal(err)
	}
	waitFor(func(s State) bool { return s.Status == "ended" })
	if p := engine.State().Position; math.Abs(p-1.5) > 0.05 {
		t.Fatalf("end position %.3f", p)
	}
	engine.Stop()
	if s := engine.State(); s.Status != "stopped" || s.Position != 0 {
		t.Fatalf("stop: %+v", s)
	}
}
