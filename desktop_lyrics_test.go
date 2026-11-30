package main

import (
	"testing"

	"aplite/internal/audio"
	"aplite/internal/media"
)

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
