package audio

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const (
	sampleRate     = 48000
	channels       = 2
	bytesPerSecond = sampleRate * channels * 2 // signed 16-bit stereo
	inputFormats   = "wav,w64,mp3,flac,ogg,wsaud,asf,asf_o,mov,mp4,m4a,3gp,3g2,mj2,aac,aiff,ape,wv,matroska,webm,amr"
)

type Metadata struct {
	Title    string  `json:"title"`
	Artist   string  `json:"artist"`
	Duration float64 `json:"duration"`
}

func ffmpegPath() (string, error) {
	name := "ffmpeg"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	var candidates []string
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates, filepath.Join(dir, "bin", name))
		if runtime.GOOS == "darwin" {
			candidates = append(candidates, filepath.Join(dir, "..", "Resources", "bin", name))
		}
	}
	if path, err := exec.LookPath(name); err == nil {
		candidates = append(candidates, path)
	}
	if runtime.GOOS == "darwin" {
		candidates = append(candidates, "/opt/homebrew/bin/ffmpeg", "/usr/local/bin/ffmpeg")
	}
	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() &&
			(runtime.GOOS == "windows" || info.Mode().Perm()&0111 != 0) {
			return path, nil
		}
	}
	return "", errors.New("FFmpeg audio decoder was not found")
}

func inputArgs(path string, offset float64) ([]string, error) {
	full, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(full)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("audio input must be a regular file")
	}
	if offset < 0 || math.IsInf(offset, 0) || math.IsNaN(offset) {
		return nil, errors.New("invalid seek time")
	}
	args := []string{"-nostdin", "-hide_banner", "-filter_threads", "1", "-threads", "1",
		"-protocol_whitelist", "file", "-format_whitelist", inputFormats}
	// Westwood AUD has no timestamp index. Its demuxer can return the wrong
	// sample when byte-seeking, so trim the decoded stream for this format.
	accurateTrim := strings.EqualFold(filepath.Ext(full), ".aud")
	timestamp := strconv.FormatFloat(offset, 'f', 6, 64)
	if offset > 0 && !accurateTrim {
		args = append(args, "-ss", timestamp)
	}
	args = append(args, "-i", full, "-map", "0:a:0", "-vn", "-sn", "-dn")
	if offset > 0 && accurateTrim {
		args = append(args, "-ss", timestamp)
	}
	return args, nil
}

// Drain all diagnostics, retaining a bounded prefix even for malformed inputs.
type limitedLog struct{ data bytes.Buffer }

func (l *limitedLog) Write(p []byte) (int, error) {
	const limit = 64 << 10
	n := len(p)
	if remaining := limit - l.data.Len(); remaining > 0 {
		l.data.Write(p[:min(remaining, n)])
	}
	return n, nil
}

var durationLine = regexp.MustCompile(`(?m)^\s*Duration:\s*(\d+):(\d+):(\d+(?:\.\d+)?)`)
var tagLine = regexp.MustCompile(`(?mi)^\s*(title|artist)\s*:\s*([^\r\n]+)`)

// Probe opens only the container and requests zero output samples. This keeps
// library scans independent of the audio device and reuses the bundled decoder.
func Probe(path string) (Metadata, error) {
	var meta Metadata
	decoder, err := ffmpegPath()
	if err != nil {
		return meta, err
	}
	args, err := inputArgs(path, 0)
	if err != nil {
		return meta, err
	}
	args = append(args, "-t", "0", "-f", "s16le", "-acodec", "pcm_s16le", "pipe:1")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, decoder, args...)
	configureCommand(cmd)
	var log limitedLog
	cmd.Stderr = &log
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return meta, ctx.Err()
		}
		return meta, diagnostic(err, log.data.String())
	}
	// Output metadata can differ from the source, especially with raw PCM.
	source, _, _ := strings.Cut(log.data.String(), "Stream mapping:")
	if fields := durationLine.FindStringSubmatch(source); fields != nil {
		h, _ := strconv.ParseFloat(fields[1], 64)
		m, _ := strconv.ParseFloat(fields[2], 64)
		s, _ := strconv.ParseFloat(fields[3], 64)
		meta.Duration = 3600*h + 60*m + s
	}
	for _, entry := range tagLine.FindAllStringSubmatch(source, -1) {
		value := strings.TrimSpace(entry[2])
		switch strings.ToLower(entry[1]) {
		case "title":
			if meta.Title == "" {
				meta.Title = value
			}
		case "artist":
			if meta.Artist == "" {
				meta.Artist = value
			}
		}
	}
	return meta, nil
}

func diagnostic(err error, log string) error {
	lines := strings.Split(strings.TrimSpace(log), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(lines[i]); line != "" {
			return fmt.Errorf("FFmpeg: %s (%w)", line, err)
		}
	}
	return fmt.Errorf("FFmpeg: %w", err)
}

// The pipe remains readable after the child exits so that the output player
// drains the last samples. A reader receives a decoder error only after Wait.
type pcmStream struct {
	pipe    *os.File
	cmd     *exec.Cmd
	done    chan struct{}
	waitErr error
	bytes   atomic.Int64
	eof     atomic.Bool
}

func decode(path string, offset float64) (*pcmStream, error) {
	exe, err := ffmpegPath()
	if err != nil {
		return nil, err
	}
	args, err := inputArgs(path, offset)
	if err != nil {
		return nil, err
	}
	args = append([]string{"-v", "error"}, args...)
	args = append(args, "-ac", "2", "-ar", "48000", "-f", "s16le", "-acodec", "pcm_s16le", "pipe:1")
	cmd := exec.Command(exe, args...)
	configureCommand(cmd)
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	cmd.Stdout = w
	var log limitedLog
	cmd.Stderr = &log
	if err = cmd.Start(); err != nil {
		r.Close()
		w.Close()
		return nil, err
	}
	w.Close()
	s := &pcmStream{pipe: r, cmd: cmd, done: make(chan struct{})}
	go func() {
		if err := cmd.Wait(); err != nil {
			s.waitErr = diagnostic(err, log.data.String())
		}
		close(s.done)
	}()
	return s, nil
}

func (s *pcmStream) Read(p []byte) (int, error) {
	n, err := s.pipe.Read(p)
	s.bytes.Add(int64(n))
	if errors.Is(err, io.EOF) {
		<-s.done
		s.eof.Store(true)
		if s.waitErr != nil {
			err = s.waitErr
		}
	}
	return n, err
}

func (s *pcmStream) close() {
	select {
	case <-s.done:
	default:
		_ = s.cmd.Process.Kill()
	}
	_ = s.pipe.Close()
	<-s.done
}
