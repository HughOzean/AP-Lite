package update

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"testing"
)

func TestPortableUpdatePreservesLibraryAndRollsBack(t *testing.T) {
	dest := t.TempDir()
	write := func(root, name, value string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name, want string) {
		data, err := os.ReadFile(filepath.Join(dest, name))
		if err != nil || string(data) != want {
			t.Fatalf("%s: %q, %v", name, data, err)
		}
	}
	prepare := func() string {
		dir := filepath.Join(t.TempDir(), "AP-Lite-Windows")
		for _, name := range []string{"APLite.exe", "bin/ffmpeg.exe", "Licenses/FFmpeg.txt"} {
			write(dir, name, "new")
		}
		return dir
	}
	for _, name := range []string{"APLite.exe", "bin/ffmpeg.exe", "Library/我的歌单.m3u8"} {
		write(dest, name, "old")
	}
	path, _ := windows.UTF16PtrFromString(filepath.Join(dest, "APLite.exe"))
	locked, err := windows.CreateFile(path, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = replaceInstallation(dest, prepare())
	windows.CloseHandle(locked)
	if err == nil {
		t.Fatal("unexpectedly replaced a locked executable")
	}
	read("APLite.exe", "old")
	read("bin/ffmpeg.exe", "old")
	read("Library/我的歌单.m3u8", "old")
	if err = replaceInstallation(dest, prepare()); err != nil {
		t.Fatal(err)
	}
	read("APLite.exe", "new")
	read("bin/ffmpeg.exe", "new")
	read("Library/我的歌单.m3u8", "old")
}
