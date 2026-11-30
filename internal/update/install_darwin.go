package update

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

func installation(exe string) (string, error) {
	if !filepath.IsAbs(exe) || filepath.Base(exe) != "APLite" {
		return "", errors.New("open the installed AP Lite.app to update")
	}
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if filepath.Ext(bundle) != ".app" || exe != filepath.Join(bundle, "Contents", "MacOS", "APLite") || strings.Contains(bundle, "/AppTranslocation/") {
		return "", errors.New("move AP Lite.app to a writable Applications folder before updating")
	}
	return bundle, nil
}
func workParent(bundle string) string { return filepath.Dir(bundle) }
func waitForExit(pid int) error {
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		err := unix.Kill(pid, 0)
		if errors.Is(err, unix.ESRCH) {
			return nil
		}
		if err != nil {
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("timed out waiting for the old player to exit")
}
func replaceInstallation(dest, prepared string) error {
	for _, file := range []string{"Contents/MacOS/APLite", "Contents/Resources/bin/ffmpeg"} {
		info, err := os.Stat(filepath.Join(prepared, file))
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
			return errors.New("missing executable in signed update")
		}
	}
	if out, err := exec.Command("/usr/bin/codesign", "--verify", "--deep", "--strict", prepared).CombinedOutput(); err != nil {
		return fmt.Errorf("macOS bundle signature: %s: %w", out, err)
	}
	// Both directories reside on the same volume. On failure the old bundle stays in place.
	return unix.RenameatxNp(unix.AT_FDCWD, dest, unix.AT_FDCWD, prepared, unix.RENAME_SWAP)
}
func relaunch(bundle string) error { return exec.Command("/usr/bin/open", bundle).Run() }
