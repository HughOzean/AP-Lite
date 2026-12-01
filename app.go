package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"aplite/internal/audio"
	"aplite/internal/media"
	"aplite/internal/platform"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type Settings struct {
	SubtitleStyle  SubtitleStyle `json:"subtitleStyle"`
	Language       string        `json:"language"`
	Dark           bool          `json:"dark"`
	AutoFolder     bool          `json:"autoFolder"`
	FloatingLyrics bool          `json:"floatingLyrics"`
	ContextMenu    bool          `json:"contextMenu"`
	Formats        []string      `json:"formats"`
	Volume         float64       `json:"volume"`
	Platform       string        `json:"platform"`
}
type App struct {
	mu        sync.Mutex
	ctx       context.Context
	settings  Settings
	engine    *audio.Engine
	updates   appUpdates
	mini      miniWindow
	lyrics    desktopLyrics
	transport sync.Mutex
	pending   []string
	listening bool
}

func settingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "AP Lite", "settings.json"), nil
}
func newApp() *App {
	settings := Settings{SubtitleStyle: defaultSubtitleStyle, Language: "zh", Dark: true, Volume: .8, Formats: []string{"wav", "mp3", "flac", "ogg", "aud", "wma"}, Platform: runtime.GOOS}
	if path, err := settingsPath(); err == nil {
		if raw, err := os.ReadFile(path); err == nil {
			candidate := settings
			if err = json.Unmarshal(raw, &candidate); err == nil {
				if !candidate.SubtitleStyle.valid() {
					candidate.SubtitleStyle = defaultSubtitleStyle
				}
				if validSettings(candidate) {
					settings = candidate
				}
			}
		}
	}
	settings.Platform = runtime.GOOS
	if runtime.GOOS != "windows" {
		settings.ContextMenu = false
	}
	app := &App{settings: settings, engine: audio.New()}
	app.lyrics.state = app.engine.State
	app.engine.SetVolume(settings.Volume)
	return app
}
func validSettings(s Settings) bool {
	if !s.SubtitleStyle.valid() || s.Language != "zh" && s.Language != "en" || s.Volume < 0 || s.Volume > 1 || math.IsNaN(s.Volume) {
		return false
	}
	allowed := platform.SupportedFormats()
	for _, f := range s.Formats {
		if !slices.Contains(allowed, f) {
			return false
		}
	}
	return true
}
func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	a.settings.SubtitleStyle.apply()
	a.lyrics.ended = func() { wruntime.EventsEmit(ctx, "playback-ended") }
	if a.settings.FloatingLyrics {
		if err := a.lyrics.enable(true); err != nil {
			log.Print(err)
			a.settings.FloatingLyrics = false
		}
	}
	a.mu.Unlock()
	a.startUpdates(ctx)
}
func (a *App) shutdown(context.Context) { a.Stop(); a.stopUpdates() }
func (a *App) SetMiniMode(enabled bool) error {
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	return a.mini.set(ctx, enabled)
}
func (a *App) GetSettings() Settings { a.mu.Lock(); defer a.mu.Unlock(); return a.settings }
func (a *App) SaveSettings(s Settings) (Settings, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if s.SubtitleStyle == (SubtitleStyle{}) {
		s.SubtitleStyle = a.settings.SubtitleStyle
	}
	if !validSettings(s) {
		return a.settings, errors.New("invalid preferences")
	}
	s.Platform = runtime.GOOS
	if s.Platform != "windows" {
		s.ContextMenu = false
	}
	path, err := settingsPath()
	if err != nil {
		return a.settings, err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return a.settings, err
	}
	changeMenu := s.ContextMenu != a.settings.ContextMenu || s.ContextMenu && s.Language != a.settings.Language
	if changeMenu {
		if err = platform.SetContextMenu(s.ContextMenu, s.Language); err != nil {
			return a.settings, err
		}
	}
	changeLyrics := s.FloatingLyrics != a.settings.FloatingLyrics
	if changeLyrics {
		if err = a.lyrics.enable(s.FloatingLyrics); err != nil {
			if changeMenu {
				err = errors.Join(err, platform.SetContextMenu(a.settings.ContextMenu, a.settings.Language))
			}
			return a.settings, err
		}
	}
	err = media.AtomicWrite(path, func(w io.Writer) error { return json.NewEncoder(w).Encode(s) })
	if err != nil {
		if changeLyrics {
			err = errors.Join(err, a.lyrics.enable(a.settings.FloatingLyrics))
		}
		if changeMenu {
			err = errors.Join(err, platform.SetContextMenu(a.settings.ContextMenu, a.settings.Language))
		}
		return a.settings, err
	}
	if a.ctx != nil && s.Dark != a.settings.Dark {
		if s.Dark {
			wruntime.WindowSetDarkTheme(a.ctx)
		} else {
			wruntime.WindowSetLightTheme(a.ctx)
		}
	}
	if s.SubtitleStyle != a.settings.SubtitleStyle {
		s.SubtitleStyle.apply()
	}
	a.settings = s
	a.engine.SetVolume(s.Volume)
	return s, nil
}
func (a *App) ApplyDefaults(formats []string) error { return platform.SetDefaults(formats) }
func (a *App) Play(path string, offset float64) error {
	a.transport.Lock()
	defer a.transport.Unlock()
	if err := a.engine.Play(path, offset); err != nil {
		a.lyrics.setTrack("")
		return err
	}
	a.lyrics.setTrack(path)
	return nil
}
func (a *App) Pause() {
	a.transport.Lock()
	defer a.transport.Unlock()
	a.engine.Pause()
	a.lyrics.refresh()
}
func (a *App) Resume() {
	a.transport.Lock()
	defer a.transport.Unlock()
	a.engine.Resume()
	a.lyrics.refresh()
}
func (a *App) Stop() {
	a.transport.Lock()
	defer a.transport.Unlock()
	a.lyrics.setTrack("")
	a.engine.Stop()
}
func (a *App) Playback() audio.State                        { return a.engine.State() }
func (a *App) SetVolume(volume float64)                     { a.engine.SetVolume(volume) }
func (a *App) Metadata(path string) (audio.Metadata, error) { return audio.Probe(path) }
func (a *App) ReadLyrics(path string) ([]media.Line, error) { return media.Lyrics(path) }
func (a *App) ImportPaths(paths []string) media.ImportResult {
	return media.Import(paths, a.GetSettings().AutoFolder)
}

func (a *App) OpenFiles() (media.ImportResult, error) {
	label := "音频和播放列表"
	title := "打开音频或播放列表"
	if a.GetSettings().Language == "en" {
		label = "Audio and playlists"
		title = "Open audio files or playlists"
	}
	pattern := "*." + strings.Join(platform.SupportedFormats(), ";*.")
	paths, err := wruntime.OpenMultipleFilesDialog(a.ctx, wruntime.OpenDialogOptions{Title: title, Filters: []wruntime.FileFilter{{DisplayName: label, Pattern: pattern}}})
	if err != nil {
		return media.ImportResult{}, err
	}
	return a.ImportPaths(paths), nil
}
func (a *App) SavePlaylist(paths []string) (bool, error) {
	label := "播放列表"
	if a.GetSettings().Language == "en" {
		label = "Playlist"
	}
	path, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{Title: label, DefaultFilename: label + ".m3u8", CanCreateDirectories: true, Filters: []wruntime.FileFilter{{DisplayName: "M3U8", Pattern: "*.m3u8"}}})
	if err != nil || path == "" {
		return false, err
	}
	if !strings.EqualFold(filepath.Ext(path), ".m3u8") && !strings.EqualFold(filepath.Ext(path), ".m3u") {
		path += ".m3u8"
		// A native overwrite prompt may have referred to the unsuffixed path.
		if _, err = os.Stat(path); err == nil {
			return false, os.ErrExist
		}
	}
	err = media.WritePlaylist(path, paths)
	return err == nil, err
}

// Register the frontend listener before draining startup events. An open event
// arriving on either side of this handoff is delivered exactly once.
func (a *App) PendingPaths() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.listening = true
	paths := a.pending
	a.pending = nil
	if paths == nil {
		return []string{}
	}
	return paths
}
func (a *App) openFromOS(cwd string, args []string) {
	paths := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == "" || strings.HasPrefix(arg, "-psn_") {
			continue
		}
		if !filepath.IsAbs(arg) {
			arg = filepath.Join(cwd, arg)
		}
		p, err := filepath.Abs(arg)
		if err != nil {
			log.Print(err)
			continue
		}
		paths = append(paths, p)
	}
	a.mu.Lock()
	ctx := a.ctx
	ready := ctx != nil && a.listening
	if !ready {
		a.pending = append(a.pending, paths...)
	}
	a.mu.Unlock()
	if ready {
		wruntime.WindowUnminimise(ctx)
		wruntime.WindowShow(ctx)
		if len(paths) > 0 {
			wruntime.EventsEmit(ctx, "open-paths", paths)
		}
	}
}
