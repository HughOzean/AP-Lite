package update

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

func installation(exe string) (string, error) {
	if !filepath.IsAbs(exe) || !strings.EqualFold(filepath.Base(exe), "APLite.exe") {
		return "", errors.New("run APLite.exe from the extracted player folder before updating")
	}
	return filepath.Dir(exe), nil
}
func workParent(folder string) string { return folder }
func waitForExit(pid int) error {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return nil
	}
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	result, err := windows.WaitForSingleObject(h, 90000)
	if err != nil {
		return err
	}
	if result != windows.WAIT_OBJECT_0 {
		return errors.New("timed out waiting for the old player to exit")
	}
	return nil
}
func replaceInstallation(dest, prepared string) error {
	// Never replace the portable folder wholesale: users may keep music or M3Us in it.
	var files []string
	err := filepath.WalkDir(prepared, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(prepared, path)
		if err != nil {
			return err
		}
		if rel != "APLite.exe" && rel != filepath.Join("bin", "ffmpeg.exe") && filepath.Dir(rel) != "Licenses" {
			return errors.New("unknown file in portable update")
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		return err
	}
	for _, required := range []string{"APLite.exe", filepath.Join("bin", "ffmpeg.exe")} {
		if st, err := os.Stat(filepath.Join(prepared, required)); err != nil || !st.Mode().IsRegular() {
			return errors.New("incomplete portable update")
		}
	}
	// Install the entry point last. Each rename replaces one complete file.
	sort.SliceStable(files, func(i, j int) bool { return files[i] != "APLite.exe" && files[j] == "APLite.exe" })
	backup := filepath.Join(filepath.Dir(prepared), "rollback")
	// dest is the running player's own directory. Its ancestors can legitimately
	// have junctions or 8.3 aliases. Only inspect the archive's managed children.
	var applied, createdDirs []string
	var dirHandles []windows.Handle
	for _, name := range []string{"bin", "Licenses"} {
		dir := filepath.Join(dest, name)
		if err = os.Mkdir(dir, 0755); err == nil {
			createdDirs = append(createdDirs, dir)
		} else if !errors.Is(err, fs.ErrExist) {
			break
		}
		var h windows.Handle
		h, err = pinPlainDirectory(dir)
		if err != nil {
			break
		}
		dirHandles = append(dirHandles, h)
	}
	defer func() {
		for _, h := range dirHandles {
			windows.CloseHandle(h)
		}
		if err != nil {
			for _, dir := range createdDirs {
				_ = os.Remove(dir)
			}
		}
	}()
	if err != nil {
		return err
	}
	existing := make(map[string]bool)
	for _, name := range files {
		target := filepath.Join(dest, name)
		info, e := os.Lstat(target)
		if e == nil {
			if !info.Mode().IsRegular() || info.Sys().(*syscall.Win32FileAttributeData).FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
				err = errors.New("unexpected existing portable file")
				break
			}
			saved := filepath.Join(backup, name)
			if err = os.MkdirAll(filepath.Dir(saved), 0700); err != nil {
				break
			}
			if err = copyFile(target, saved, 0600); err != nil {
				break
			}
			existing[name] = true
		} else if !errors.Is(e, fs.ErrNotExist) {
			err = e
			break
		}
		if err = os.Rename(filepath.Join(prepared, name), target); err != nil {
			break
		}
		applied = append(applied, name)
	}
	if err != nil {
		for i := len(applied) - 1; i >= 0; i-- {
			name := applied[i]
			target := filepath.Join(dest, name)
			if existing[name] {
				err = errors.Join(err, os.Rename(filepath.Join(backup, name), target))
			} else {
				err = errors.Join(err, os.Remove(target))
			}
		}
	}
	return err
}

// OPEN_REPARSE_POINT inspects the directory entry itself. Keeping the handle
// open without FILE_SHARE_DELETE prevents it from being moved during the swap.
func pinPlainDirectory(path string) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	h, err := windows.CreateFile(name, windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return 0, err
	}
	var info windows.ByHandleFileInformation
	err = windows.GetFileInformationByHandle(h, &info)
	if err == nil && (info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0) {
		err = errors.New("linked or invalid portable installation directory")
	}
	if err != nil {
		windows.CloseHandle(h)
		return 0, err
	}
	return h, nil
}
func relaunch(dir string) error {
	c := exec.Command(filepath.Join(dir, "APLite.exe"))
	c.Dir = dir
	return detached(c)
}
