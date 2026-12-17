package media

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestWebVTTSidecarTimeline(t *testing.T) {
	dir := t.TempDir()
	track := writeFile(t, filepath.Join(dir, "Night Walk.flac"), nil)
	vtt := `WEBVTT - Night Walk

NOTE this comment contains a time range
00:00.100 --> 00:00.200
comment, not a subtitle

STYLE
::cue { color: yellow; }

REGION
id:lyrics

intro
00:01.250 --> 00:05.000 align:start position:10%
<v Ana><b>Hello</b> &amp; &lt;goodbye&gt;
<00:02.000>晚安</v>

00:03.000 --> 00:04.500
second voice

00:05.000 --> 00:06.000
no gap

01:00:00.050 --> 01:00:01.000
last line`
	writeFile(t, filepath.Join(dir, "night walk.VTT"), []byte("\ufeff"+strings.ReplaceAll(vtt, "\n", "\r\n")))
	lines, err := Lyrics(track)
	if err != nil {
		t.Fatal(err)
	}
	want := []Line{
		{1.25, "Hello & <goodbye>\n晚安"},
		{3, "second voice"},
		{4.5, "Hello & <goodbye>\n晚安"},
		{5, "no gap"},
		{6, ""},
		{3600.05, "last line"},
		{3601, ""},
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("timeline = %#v, want %#v", lines, want)
	}
}

func TestLyricsPreferExistingLRCToVTT(t *testing.T) {
	dir := t.TempDir()
	track := writeFile(t, filepath.Join(dir, "Track.mp3"), nil)
	writeFile(t, filepath.Join(dir, "Track.vtt"), []byte("WEBVTT\n\n00:01.000 --> 00:02.000\nsubtitle\n"))
	writeFile(t, filepath.Join(dir, "track.LRC"), []byte("[00:00]song lyrics"))
	lines, err := Lyrics(track)
	if err != nil || !reflect.DeepEqual(lines, []Line{{0, "song lyrics"}}) {
		t.Fatalf("expected existing LRC lyrics, got %#v, %v", lines, err)
	}
}
