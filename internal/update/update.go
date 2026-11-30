package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type State struct {
	Status  string `json:"status"`
	Current string `json:"current"`
	Latest  string `json:"latest"`
	Error   string `json:"error"`
}
type Manager struct {
	mu                 sync.Mutex
	state              State
	notify             func(State)
	ctx                context.Context
	cancel             context.CancelFunc
	cache, exe         string
	checking, applying bool
}

func New(notify func(State)) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{state: State{Status: "idle", Current: Version}, ctx: ctx, cancel: cancel, notify: notify}
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err == nil {
		m.exe = exe
		m.cache, err = cacheFor(exe)
	}
	key, _ := platform()
	if _, vErr := numbers(Version); vErr != nil || PublicKey == "" || key == "" {
		m.state.Status = "unsupported"
		return m
	}
	if err != nil {
		m.state.Status = "error"
		m.state.Error = err.Error()
		return m
	}
	if data, err := limitedFile(filepath.Join(m.cache, "last-error.txt"), 8192); err == nil {
		m.state.Status = "error"
		m.state.Error = string(data)
		_ = os.Remove(filepath.Join(m.cache, "last-error.txt"))
	}
	go func() {
		timer := time.NewTimer(4 * time.Second)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				m.Check()
				timer.Reset(6 * time.Hour)
			}
		}
	}()
	return m
}
func cacheFor(exe string) (string, error) {
	d, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	id := sha256.Sum256([]byte(exe))
	return filepath.Join(d, "AP Lite", "updates", hex.EncodeToString(id[:12])), nil
}
func (m *Manager) State() State { m.mu.Lock(); defer m.mu.Unlock(); return m.state }
func (m *Manager) set(status, latest string, err error) {
	m.mu.Lock()
	m.state.Status = status
	m.state.Latest = latest
	m.state.Error = ""
	if err != nil {
		m.state.Error = err.Error()
	}
	s := m.state
	m.mu.Unlock()
	if m.ctx.Err() == nil && m.notify != nil {
		m.notify(s)
	}
}
func (m *Manager) Check() {
	m.mu.Lock()
	if m.ctx.Err() != nil || m.state.Status == "unsupported" || m.state.Status == "ready" || m.checking || m.applying || m.cache == "" {
		m.mu.Unlock()
		return
	}
	m.checking = true
	m.mu.Unlock()
	go func() {
		defer func() { m.mu.Lock(); m.checking = false; m.mu.Unlock() }()
		m.set("checking", "", nil)
		version, available, err := m.fetch()
		if err != nil {
			m.set("error", version, err)
			return
		}
		if available {
			m.set("ready", version, nil)
		} else {
			m.set("current", version, nil)
		}
	}()
}

var client = &http.Client{Timeout: 4 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
	if len(via) >= 8 || req.URL.Scheme != "https" || req.URL.User != nil {
		return errors.New("invalid release redirect")
	}
	return nil
}}

func limitedRead(r io.Reader, n int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, n+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > n {
		return nil, errors.New("release file exceeds size limit")
	}
	return b, nil
}
func response(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "AP-Lite/"+Version)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GitHub Releases returned HTTP %d", resp.StatusCode)
	}
	return resp.Body, nil
}
func metadata(ctx context.Context, filename string) ([]byte, error) {
	r, err := response(ctx, releases+"/latest/download/"+filename)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return limitedRead(r, 64<<10)
}
func (m *Manager) fetch() (string, bool, error) {
	key, name := platform()
	raw, err := metadata(m.ctx, "update.json")
	if err != nil {
		return "", false, err
	}
	signature, err := metadata(m.ctx, "update.json.sig")
	if err != nil {
		return "", false, err
	}
	meta, a, err := verify(raw, signature, PublicKey, key, name)
	if err != nil {
		return "", false, err
	}
	ok, err := newer(meta.Version, Version)
	if !ok || err != nil {
		return meta.Version, false, err
	}
	m.set("downloading", meta.Version, nil)
	if err = os.MkdirAll(m.cache, 0700); err != nil {
		return meta.Version, false, err
	}
	archive := filepath.Join(m.cache, "update.zip")
	if err = checkArchive(archive, a); err != nil {
		body, err := response(m.ctx, releases+"/download/v"+meta.Version+"/"+a.Name)
		if err != nil {
			return meta.Version, false, err
		}
		defer body.Close()
		err = writeAtomic(archive, 0600, func(w io.Writer) error { return hashCopy(w, body, a) })
		if err != nil {
			return meta.Version, false, err
		}
	}
	for file, bytes := range map[string][]byte{"update.json": raw, "update.json.sig": signature} {
		err = writeAtomic(filepath.Join(m.cache, file), 0600, func(w io.Writer) error { _, err := w.Write(bytes); return err })
		if err != nil {
			return meta.Version, false, err
		}
	}
	return meta.Version, true, nil
}
func hashCopy(w io.Writer, r io.Reader, a asset) error {
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, hash), io.LimitReader(r, a.Size+1))
	if err != nil {
		return err
	}
	if n != a.Size || !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), a.SHA256) {
		return errors.New("update package size or SHA-256 verification failed")
	}
	return nil
}
func checkArchive(path string, a asset) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return hashCopy(io.Discard, f, a)
}
func writeAtomic(path string, mode os.FileMode, write func(io.Writer) error) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".aplite-write-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = write(f)
	if err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
