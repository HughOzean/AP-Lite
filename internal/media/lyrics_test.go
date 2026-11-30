package media

import (
	"math"
	"path/filepath"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
)

func TestTimedLyricsEncodingsAndOffsets(t *testing.T) {
	// Old editors save CR-only LRC, and often use the same lyric for several stamps.
	text := "[ar:演唱者]\r[offset:+250]\r[00:02.550]尾声\r[00:00.10] [00:01:75]开场\r[00:03]\r"
	for _, encoding := range []string{"utf8-bom", "utf16le", "utf16be", "gb18030"} {
		t.Run(encoding, func(t *testing.T) {
			raw := []byte(text)
			var err error
			switch encoding {
			case "utf8-bom":
				raw = append([]byte{0xef, 0xbb, 0xbf}, raw...)
			case "utf16le":
				raw, err = unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewEncoder().Bytes(raw)
			case "utf16be":
				raw, err = unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewEncoder().Bytes(raw)
			case "gb18030":
				raw, err = simplifiedchinese.GB18030.NewEncoder().Bytes(raw)
			}
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			path := writeFile(t, filepath.Join(dir, "Track.MP3"), nil)
			writeFile(t, filepath.Join(dir, "track.LRC"), raw)
			lines, err := Lyrics(path)
			want := []Line{{0, "开场"}, {1.5, "开场"}, {2.3, "尾声"}, {2.75, ""}}
			if err != nil || len(lines) != len(want) {
				t.Fatalf("lyrics: %+v, %v", lines, err)
			}
			for i, line := range lines {
				if math.Abs(line.Time-want[i].Time) > 1e-6 || line.Text != want[i].Text {
					t.Fatalf("line %d: %+v", i, line)
				}
			}
		})
	}
}

func TestLyricsMissingAndNegativeOffset(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, filepath.Join(dir, "track.mp3"), nil)
	if lines, err := Lyrics(path); err != nil || len(lines) != 0 {
		t.Fatalf("missing sidecar: %+v, %v", lines, err)
	}
	writeFile(t, filepath.Join(dir, "track.lrc"), []byte("[00:01.0]verse\n[offset:-125]\n"))
	lines, err := Lyrics(path)
	if err != nil || len(lines) != 1 || lines[0].Time != 1.125 {
		t.Fatalf("negative offset: %+v, %v", lines, err)
	}
}
