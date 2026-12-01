package main

import (
	"os"
	"path/filepath"
	"testing"

	"aplite/internal/audio"
	"aplite/internal/media"
)

func TestDesktopVTTSeekAndPause(t *testing.T) {
	dir := t.TempDir()
	text := "WEBVTT\n\n00:01.000 --> 00:02.250\nfirst\n\n00:03.000 --> 00:04.000\nsecond\n"
	if err := os.WriteFile(filepath.Join(dir, "track.vtt"), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	lines, err := (&App{}).ReadLyrics(filepath.Join(dir, "track.mp3"))
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct {
		pos  float64
		want string
	}{
		{3, "second"}, {2.25, ""}, {1, "first"}, {0, ""}, {2.249, "first"}, {4, ""},
	} {
		got := lyricAt(lines, audio.State{Status: "paused", Position: sample.pos})
		if got != sample.want {
			t.Errorf("paused seek to %g: got %q, want %q", sample.pos, got, sample.want)
		}
	}
}

func TestDesktopLyricFollowsPlayback(t *testing.T) {
	lines := []media.Line{{Time: 1, Text: "第一行"}, {Time: 3, Text: "second"}, {Time: 5}, {Time: 6, Text: "last"}}
	for _, sample := range []struct {
		status string
		pos    float64
		want   string
	}{
		{"playing", 0, ""}, {"playing", 1, "第一行"}, {"paused", 2.5, "第一行"},
		{"playing", 3, "second"}, {"playing", 5.5, ""}, {"playing", 10, "last"},
		{"ended", 10, ""}, {"stopped", 3, ""}, {"error", 2, ""},
	} {
		got := lyricAt(lines, audio.State{Status: sample.status, Position: sample.pos})
		if got != sample.want {
			t.Errorf("%s @ %f: got %q, want %q", sample.status, sample.pos, got, sample.want)
		}
	}
}
