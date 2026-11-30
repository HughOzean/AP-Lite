package update

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const helperFlag = "--ap-lite-update-helper"

func helperPath(cache string) string {
	name := "installer"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(cache, name)
}
func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	return writeAtomic(dst, mode, func(w io.Writer) error { _, err := io.Copy(w, in); return err })
}
func detached(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// Apply starts a private copy of the old executable outside its installation.
// The helper waits for the player to exit before touching any program files.
func (m *Manager) Apply(restart bool) error {
	m.mu.Lock()
	if m.applying {
		m.mu.Unlock()
		return nil
	}
	if m.state.Status != "ready" {
		m.mu.Unlock()
		return errors.New("no verified update is ready")
	}
	m.applying = true
	version := m.state.Latest
	m.mu.Unlock()
	err := m.startHelper(restart)
	if err != nil {
		m.mu.Lock()
		m.applying = false
		m.mu.Unlock()
		m.set("error", version, err)
		return err
	}
	m.set("applying", version, nil)
	return nil
}
func (m *Manager) startHelper(restart bool) error {
	dest, err := installation(m.exe)
	if err != nil {
		return err
	}
	// Report read-only/translocated installations before quitting the player.
	probe, err := os.CreateTemp(workParent(dest), ".aplite-permission-*")
	if err != nil {
		return fmt.Errorf("the app installation must be writable: %w", err)
	}
	probe.Close()
	os.Remove(probe.Name())
	helper := helperPath(m.cache)
	if err := copyFile(m.exe, helper, 0700); err != nil {
		return err
	}
	cmd := exec.Command(helper, helperFlag, m.exe, strconv.Itoa(os.Getpid()), strconv.FormatBool(restart))
	cmd.Dir = m.cache
	return detached(cmd)
}
func (m *Manager) Close() {
	m.cancel()
	if m.State().Status == "ready" {
		if err := m.Apply(false); err != nil {
			recordError(m.cache, err)
		}
	}
}
func recordError(cache string, err error) {
	_ = os.WriteFile(filepath.Join(cache, "last-error.txt"), []byte(err.Error()), 0600)
}

// RunHelper recognizes only the internal install mode of the copied binary.
func RunHelper(args []string) bool {
	if len(args) == 0 || args[0] != helperFlag {
		return false
	}
	if len(args) != 4 {
		return true
	}
	exe := args[1]
	pid, err := strconv.Atoi(args[2])
	if err != nil || pid <= 0 {
		return true
	}
	restart, err := strconv.ParseBool(args[3])
	if err != nil {
		return true
	}
	self, err := os.Executable()
	if err != nil {
		return true
	}
	self, err = filepath.EvalSymlinks(self)
	if err != nil {
		return true
	}
	cache, err := cacheFor(exe)
	if err != nil {
		return true
	}
	expected, err := filepath.EvalSymlinks(helperPath(cache))
	if err != nil || self != expected {
		return true
	}
	dest, err := installation(exe)
	if err != nil {
		recordError(cache, err)
		return true
	}
	if err = waitForExit(pid); err != nil {
		recordError(cache, err)
		return true
	}
	// A second installation may have updated the target while this helper waited.
	if err = sameContents(self, exe); err != nil {
		recordError(cache, err)
		return true
	}
	err = install(cache, dest)
	if err != nil {
		recordError(cache, err)
	} else {
		for _, name := range []string{"update.zip", "update.json", "update.json.sig", "last-error.txt"} {
			_ = os.Remove(filepath.Join(cache, name))
		}
	}
	if restart {
		if launchErr := relaunch(dest); launchErr != nil {
			recordError(cache, errors.Join(err, launchErr))
		}
	}
	return true
}
func sameContents(a, b string) error {
	digest := func(p string) ([]byte, error) {
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		h := sha256.New()
		_, err = io.Copy(h, f)
		return h.Sum(nil), err
	}
	x, err := digest(a)
	if err != nil {
		return err
	}
	y, err := digest(b)
	if err != nil {
		return err
	}
	if !bytes.Equal(x, y) {
		return errors.New("installed player changed before update")
	}
	return nil
}
func install(cache, dest string) error {
	data, err := limitedFile(filepath.Join(cache, "update.json"), 64<<10)
	if err != nil {
		return err
	}
	signature, err := limitedFile(filepath.Join(cache, "update.json.sig"), 64<<10)
	if err != nil {
		return err
	}
	key, name := platform()
	m, a, err := verify(data, signature, PublicKey, key, name)
	if err != nil {
		return err
	}
	ok, err := newer(m.Version, Version)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("update is not newer than the installed version")
	}
	archive, err := os.Open(filepath.Join(cache, "update.zip"))
	if err != nil {
		return err
	}
	defer archive.Close()
	// Verify and read ZIP entries from the same open file.
	if err = hashCopy(io.Discard, archive, a); err != nil {
		return err
	}
	z, err := zip.NewReader(archive, a.Size)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp(workParent(dest), ".aplite-install-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	pkg := "AP-Lite-Windows"
	if runtime.GOOS == "darwin" {
		pkg = "AP Lite.app"
	}
	if err = extract(z, work, pkg); err != nil {
		return err
	}
	return replaceInstallation(dest, filepath.Join(work, pkg))
}
func extract(z *zip.Reader, to, root string) error {
	if len(z.File) > 8192 {
		return errors.New("too many archive entries")
	}
	var total uint64
	for _, entry := range z.File {
		name := strings.TrimSuffix(entry.Name, "/")
		if !fs.ValidPath(name) || strings.ContainsAny(name, "\\:\x00") {
			return errors.New("invalid path in release archive")
		}
		if name == "__MACOSX" || strings.HasPrefix(name, "__MACOSX/") {
			continue
		}
		if name != root && !strings.HasPrefix(name, root+"/") {
			return errors.New("unexpected release archive layout")
		}
		rel, err := filepath.Localize(name)
		if err != nil {
			return err
		}
		path := filepath.Join(to, rel)
		if entry.FileInfo().IsDir() {
			if err = os.MkdirAll(path, 0755); err != nil {
				return err
			}
			continue
		}
		if !entry.Mode().IsRegular() || entry.UncompressedSize64 > 512<<20-total {
			return errors.New("unsupported or oversized archive entry")
		}
		total += entry.UncompressedSize64
		if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err = extractFile(entry, path); err != nil {
			return err
		}
	}
	return nil
}
func extractFile(entry *zip.File, path string) error {
	r, err := entry.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	mode := os.FileMode(0644)
	if entry.Mode().Perm()&0111 != 0 {
		mode = 0755
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, io.LimitReader(r, int64(entry.UncompressedSize64)+1))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if uint64(n) != entry.UncompressedSize64 {
		return errors.New("incomplete release archive entry")
	}
	return closeErr
}
