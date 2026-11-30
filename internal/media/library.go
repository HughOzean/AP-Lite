// Package media reads local playlists, audio file names and timed lyrics.
package media

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	unicodeencoding "golang.org/x/text/encoding/unicode"
)

const AudioFormats = "wav mp3 flac ogg aud wma m4a aac opus aiff aif"

var audioExt = func() map[string]bool {
	m := map[string]bool{}
	for _, v := range strings.Fields(AudioFormats) {
		m[v] = true
	}
	return m
}()

func ext(path string) string    { return strings.ToLower(strings.TrimPrefix(filepath.Ext(path), ".")) }
func Audio(path string) bool    { return audioExt[ext(path)] }
func playlist(path string) bool { e := ext(path); return e == "m3u" || e == "m3u8" }

type Track struct {
	Path     string  `json:"path"`
	Title    string  `json:"title"`
	Artist   string  `json:"artist"`
	Format   string  `json:"format"`
	Duration float64 `json:"duration"`
}
type ImportResult struct {
	Replace  bool     `json:"replace"`
	Tracks   []Track  `json:"tracks"`
	Warnings []string `json:"warnings"`
	Entry    string   `json:"entry"`
}

func readText(path string) (string, error) {
	// Lyrics and playlists are bounded text files. Opening a same-named
	// directory, device, or FIFO could block a media import indefinitely.
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("expected a regular text file")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	const max = 16 << 20
	raw, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return "", err
	}
	if len(raw) > max {
		return "", errors.New("file exceeds 16 MiB")
	}
	if bytes.HasPrefix(raw, []byte{0xff, 0xfe}) || bytes.HasPrefix(raw, []byte{0xfe, 0xff}) {
		raw, err = unicodeencoding.UTF16(unicodeencoding.LittleEndian, unicodeencoding.ExpectBOM).NewDecoder().Bytes(raw)
	} else {
		raw = bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
		if !utf8.Valid(raw) {
			raw, err = simplifiedchinese.GB18030.NewDecoder().Bytes(raw)
		}
	}
	if err != nil {
		return "", err
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n"), nil
}

func resolveLine(base, line string) (string, error) {
	if strings.Contains(line, "://") {
		u, err := url.Parse(line)
		if err != nil || u.Scheme != "file" || (u.Host != "" && !strings.EqualFold(u.Host, "localhost")) {
			return "", errors.New("only local file paths are supported")
		}
		line = u.Path
		if runtime.GOOS == "windows" && len(line) > 2 && line[0] == '/' && line[2] == ':' {
			line = line[1:]
		}
	}
	if runtime.GOOS != "windows" && !filepath.IsAbs(line) && strings.Contains(line, `\`) {
		if _, err := os.Stat(filepath.Join(base, line)); os.IsNotExist(err) {
			line = strings.ReplaceAll(line, `\`, "/")
		}
	}
	line = filepath.FromSlash(line)
	if !filepath.IsAbs(line) {
		line = filepath.Join(base, line)
	}
	return filepath.Clean(line), nil
}

func Import(paths []string, siblings bool) ImportResult {
	r := ImportResult{Replace: len(paths) == 1 && playlist(paths[0]), Tracks: []Track{}, Warnings: []string{}}
	seen := map[string]bool{}
	add := func(p string) {
		if !Audio(p) {
			r.Warnings = append(r.Warnings, p)
			return
		}
		key := p
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if seen[key] {
			return
		}
		seen[key] = true
		fi, err := os.Stat(p)
		if err != nil || !fi.Mode().IsRegular() {
			r.Warnings = append(r.Warnings, p)
			return
		}
		if r.Entry == "" {
			r.Entry = p
		}
		r.Tracks = append(r.Tracks, Track{Path: p, Title: strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)), Format: strings.ToUpper(ext(p))})
	}
	scan := func(dir string) {
		items, err := os.ReadDir(dir)
		if err != nil {
			r.Warnings = append(r.Warnings, dir)
			return
		}
		sort.SliceStable(items, func(i, j int) bool { return strings.ToLower(items[i].Name()) < strings.ToLower(items[j].Name()) })
		for _, item := range items {
			if !item.IsDir() && Audio(item.Name()) {
				add(filepath.Join(dir, item.Name()))
			}
		}
	}
	dirs := []string{}
	dirSeen := map[string]bool{}
	for _, raw := range paths {
		if raw == "" {
			continue
		}
		p, err := filepath.Abs(raw)
		if err != nil {
			r.Warnings = append(r.Warnings, raw)
			continue
		}
		fi, err := os.Stat(p)
		if err != nil {
			r.Warnings = append(r.Warnings, p)
			continue
		}
		switch {
		case fi.IsDir():
			scan(p)
		case !fi.Mode().IsRegular():
			r.Warnings = append(r.Warnings, p)
		case playlist(p):
			txt, err := readText(p)
			if err != nil {
				r.Warnings = append(r.Warnings, p)
				continue
			}
			for _, line := range strings.Split(txt, "\n") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				target, err := resolveLine(filepath.Dir(p), line)
				if err != nil {
					r.Warnings = append(r.Warnings, line)
					continue
				}
				add(target)
			}
		case Audio(p):
			add(p)
			dir := filepath.Dir(p)
			if siblings && !dirSeen[dir] {
				dirs = append(dirs, dir)
				dirSeen[dir] = true
			}
		default:
			r.Warnings = append(r.Warnings, p)
		}
	}
	for _, d := range dirs {
		scan(d)
	}
	return r
}

// WritePlaylist uses relative paths where possible and replaces the target only after a complete write.
func WritePlaylist(path string, tracks []string) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	return AtomicWrite(path, func(w io.Writer) error {
		b := bufio.NewWriter(w)
		if _, err := fmt.Fprintln(b, "#EXTM3U"); err != nil {
			return err
		}
		for _, p := range tracks {
			if strings.ContainsAny(p, "\r\n") {
				return errors.New("a file name contains a line break")
			}
			p, err := filepath.Abs(p)
			if err != nil {
				return err
			}
			if rel, err := filepath.Rel(filepath.Dir(path), p); err == nil {
				p = rel
			}
			p = filepath.ToSlash(p)
			if strings.HasPrefix(p, "#") || strings.TrimLeftFunc(p, unicode.IsSpace) != p {
				p = "./" + p
			}
			if _, err := fmt.Fprintln(b, p); err != nil {
				return err
			}
		}
		return b.Flush()
	})
}
func AtomicWrite(path string, write func(io.Writer) error) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".aplite-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = write(f)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
