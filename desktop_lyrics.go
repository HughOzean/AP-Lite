package main

import (
	"sort"
	"sync"
	"time"

	"aplite/internal/audio"
	"aplite/internal/media"
	"aplite/internal/overlay"
)

// The overlay follows the output device clock even when the system suspends
// WebView timers. Only an enabled overlay with an open track needs a worker.
type desktopLyrics struct {
	mu      sync.Mutex
	enabled bool
	path    string
	cancel  chan struct{}
	wake    chan struct{}
	state   func() audio.State
	ended   func()
}

func (d *desktopLyrics) enable(on bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if on == d.enabled {
		return nil
	}
	if err := overlay.SetVisible(on); err != nil {
		return err
	}
	d.enabled = on
	d.restartLocked()
	return nil
}

func (d *desktopLyrics) setTrack(path string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if path == d.path && d.cancel != nil {
		select {
		case d.wake <- struct{}{}:
		default:
		}
		return
	}
	d.path = path
	d.restartLocked()
}

func (d *desktopLyrics) refresh() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.wake != nil {
		select {
		case d.wake <- struct{}{}:
		default:
		}
	}
}

func (d *desktopLyrics) restartLocked() {
	if d.cancel != nil {
		close(d.cancel)
		d.cancel = nil
		d.wake = nil
		overlay.SetText("")
	}
	if d.enabled && d.path != "" {
		d.cancel = make(chan struct{})
		d.wake = make(chan struct{}, 1)
		go d.follow(d.path, d.cancel, d.wake)
	}
}

func lyricAt(lines []media.Line, state audio.State) string {
	if state.Status != "playing" && state.Status != "paused" {
		return ""
	}
	i := sort.Search(len(lines), func(i int) bool { return lines[i].Time > state.Position })
	if i == 0 {
		return ""
	}
	return lines[i-1].Text
}

func (d *desktopLyrics) follow(path string, cancel, wake chan struct{}) {
	lines, _ := media.Lyrics(path) // The main window reports sidecar read errors.
	last := ""
	for {
		// Check the generation again after reading the file. A slow read for a
		// previous track must never overwrite the current song's caption.
		d.mu.Lock()
		if cancel != d.cancel {
			d.mu.Unlock()
			return
		}
		state := d.state()
		text := lyricAt(lines, state)
		if text != last {
			overlay.SetText(text)
			last = text
		}
		d.mu.Unlock()
		if state.Status == "ended" && d.ended != nil {
			d.ended()
		}
		// While paused or ended, transport actions wake the worker. During
		// playback, sleep until the next cue, checking for EOF within 300 ms.
		var timer *time.Timer
		var next <-chan time.Time
		if state.Status == "playing" {
			delay := 300 * time.Millisecond
			i := sort.Search(len(lines), func(i int) bool { return lines[i].Time > state.Position })
			if i < len(lines) {
				delay = min(delay, max(15*time.Millisecond, time.Duration((lines[i].Time-state.Position)*float64(time.Second))))
			}
			timer = time.NewTimer(delay)
			next = timer.C
		}
		select {
		case <-cancel:
			if timer != nil {
				timer.Stop()
			}
			return
		case <-wake:
		case <-next:
		}
		if timer != nil {
			timer.Stop()
		}
	}
}
