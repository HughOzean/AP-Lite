package audio

import (
	"errors"
	"math"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
)

type State struct {
	Status   string  `json:"status"`
	Position float64 `json:"position"`
	Error    string  `json:"error"`
}

// Oto owns one shared hardware context for the lifetime of the process. Opening
// the application, browsing a playlist or reading lyrics needs no audio device.
var device struct {
	sync.Once
	ctx *oto.Context
	err error
}

func outputDevice() (*oto.Context, error) {
	device.Do(func() {
		var ready chan struct{}
		device.ctx, ready, device.err = oto.NewContext(&oto.NewContextOptions{
			SampleRate: sampleRate, ChannelCount: channels, Format: oto.FormatSignedInt16LE,
			BufferSize: 40 * time.Millisecond,
		})
		if device.err == nil {
			<-ready
			device.err = device.ctx.Err()
		}
	})
	return device.ctx, device.err
}

type Engine struct {
	mu     sync.Mutex
	ctx    *oto.Context
	player *oto.Player
	stream *pcmStream
	volume float64
	start  float64
	state  State
}

func New() *Engine {
	return &Engine{volume: 1, state: State{Status: "stopped"}}
}

func (e *Engine) Play(path string, offset float64) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.release()
	e.state = State{Status: "stopped"}
	stream, err := decode(path, offset)
	if err != nil {
		return e.fail(err)
	}
	e.stream = stream
	ctx, err := outputDevice()
	if err != nil {
		return e.fail(err)
	}
	e.ctx = ctx
	e.player = ctx.NewPlayer(stream)
	e.player.SetBufferSize(bytesPerSecond / 6)
	e.player.SetVolume(e.volume)
	e.start = offset
	e.state = State{Status: "playing", Position: offset}
	e.player.Play()
	return nil
}

func (e *Engine) release() {
	// Closing the decoder first unblocks any pending device read, including
	// when a seek replaces a long track while its playback is paused.
	if e.stream != nil {
		e.stream.close()
		e.stream = nil
	}
	if e.player != nil {
		e.player.PauseAndStopReading()
		e.player = nil
	}
}

func (e *Engine) fail(err error) error {
	e.release()
	e.state.Status = "error"
	e.state.Error = err.Error()
	return err
}

func (e *Engine) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.release()
	e.state = State{Status: "stopped"}
}

func (e *Engine) Pause() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.refresh()
	if e.state.Status == "playing" {
		e.player.Pause()
		e.state.Status = "paused"
	}
}

func (e *Engine) Resume() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.state.Status == "paused" {
		e.player.Play()
		e.state.Status = "playing"
	}
}

func (e *Engine) SetVolume(volume float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if math.IsNaN(volume) {
		volume = 0
	}
	e.volume = max(0, min(1, volume))
	if e.player != nil {
		e.player.SetVolume(e.volume)
	}
}

func (e *Engine) State() State {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.refresh()
	return e.state
}

func (e *Engine) refresh() {
	if e.player == nil {
		return
	}
	if e.state.Status == "playing" {
		read := e.stream.bytes.Load()
		consumed := max(int64(0), read-int64(e.player.BufferedSize()))
		e.state.Position = max(e.state.Position, e.start+float64(consumed)/bytesPerSecond)
	}
	if err := e.player.Err(); err != nil {
		e.fail(err)
		return
	}
	if err := e.ctx.Err(); err != nil {
		e.fail(err)
		return
	}
	if e.state.Status != "playing" || !e.stream.eof.Load() || e.player.IsPlaying() {
		return
	}
	if e.stream.waitErr != nil {
		e.fail(e.stream.waitErr)
		return
	}
	if e.stream.bytes.Load() == 0 && e.start == 0 {
		e.fail(errors.New("audio stream contains no playable samples"))
		return
	}
	e.release()
	e.state.Status = "ended"
}
