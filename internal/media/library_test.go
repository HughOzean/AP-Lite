package media

import (
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path string, data []byte) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func pathsOf(tracks []Track) []string {
	var paths []string
	for _, track := range tracks {
		paths = append(paths, track.Path)
	}
	return paths
}

func TestPlaylistSurvivesDirectoryMove(t *testing.T) {
	base := t.TempDir()
	before := filepath.Join(base, "旧目录")
	after := filepath.Join(base, "新的目录")
	names := []string{"disc 2/中文 #1.MP3", "#opening.wav", "\u00a0bonus.flac", "a %20.ogg"}
	var paths, want []string
	for _, name := range names {
		paths = append(paths, writeFile(t, filepath.Join(before, name), nil))
		want = append(want, filepath.Join(after, name))
	}
	playlist := filepath.Join(before, "mix.m3u8")
	if err := WritePlaylist(playlist, paths); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(playlist)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), before) || !strings.Contains(string(raw), "disc 2/中文 #1.MP3") {
		t.Fatalf("playlist did not use portable relative paths: %q", raw)
	}
	if err := os.Rename(before, after); err != nil {
		t.Fatal(err)
	}
	// This track is not mapped. Enabling sibling discovery must not alter a playlist.
	writeFile(t, filepath.Join(after, "extra.wma"), nil)
	r := Import([]string{filepath.Join(after, "mix.m3u8")}, true)
	if !reflect.DeepEqual(pathsOf(r.Tracks), want) || r.Entry != want[0] || len(r.Warnings) != 0 {
		t.Fatalf("moved playlist import: %+v", r)
	}
}

func TestExternalPlaylistEntries(t *testing.T) {
	base := t.TempDir()
	a := writeFile(t, filepath.Join(base, "disc", "one.WAV"), nil)
	b := writeFile(t, filepath.Join(base, "含 % # 符号.flac"), nil)
	// file URLs use forward slashes, including for Windows drive paths.
	urlPath := filepath.ToSlash(b)
	if !strings.HasPrefix(urlPath, "/") {
		urlPath = "/" + urlPath
	}
	fileURL := url.URL{Scheme: "file", Host: "LOCALHOST", Path: urlPath}
	playlist := writeFile(t, filepath.Join(base, "mix.M3U"), []byte("\xef\xbb\xbf#EXTM3U\r\n#EXTINF:12,one\r\ndisc\\one.WAV\r\nmissing.mp3\r\nhttps://example.com/live.ogg\r\n"+fileURL.String()+"\r\n"))
	r := Import([]string{playlist}, false)
	if !reflect.DeepEqual(pathsOf(r.Tracks), []string{a, b}) || len(r.Warnings) != 2 || r.Entry != a {
		t.Fatalf("external imports: %+v", r)
	}
}

func TestExplicitTracksPrecedeFolderDiscovery(t *testing.T) {
	base := t.TempDir()
	a := writeFile(t, filepath.Join(base, "Album.AUD"), nil)
	b := writeFile(t, filepath.Join(base, "b.FLAC"), nil)
	z := writeFile(t, filepath.Join(base, "z.MP3"), nil)
	writeFile(t, filepath.Join(base, "notes.lrc"), nil)
	writeFile(t, filepath.Join(base, "sub", "other.mp3"), nil)
	for _, tc := range []struct {
		siblings bool
		want     []string
	}{{false, []string{z, b}}, {true, []string{z, b, a}}} {
		r := Import([]string{z, b, z}, tc.siblings)
		if !reflect.DeepEqual(pathsOf(r.Tracks), tc.want) || r.Entry != z || len(r.Warnings) != 0 {
			t.Fatalf("siblings=%v: %+v", tc.siblings, r)
		}
	}
}

func TestInvalidPlaylistWriteKeepsOriginal(t *testing.T) {
	base := t.TempDir()
	path := writeFile(t, filepath.Join(base, "mix.m3u8"), []byte("existing"))
	if err := WritePlaylist(path, []string{filepath.Join(base, "multiline\ntrack.wav")}); err == nil {
		t.Fatal("accepted ambiguous line break")
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != "existing" {
		t.Fatalf("target changed: %q, %v", after, err)
	}
}
