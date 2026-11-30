package platform

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	capabilities = `Software\APLite\Capabilities`
	classes      = `Software\Classes\`
	appName      = "AP Lite"
)

var changeNotify = windows.NewLazySystemDLL("shell32.dll").NewProc("SHChangeNotify")

func writeString(path, name, value string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue(name, value)
}

func removeValue(path, name string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer key.Close()
	err = key.DeleteValue(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func fileCommand(exe string) string {
	return `"` + exe + `" "%1"`
}

func registerFormat(ext, exe string) error {
	id := "APLite." + ext
	base := classes + id
	for _, value := range []struct{ path, name, data string }{
		{base, "", "AP Lite (." + ext + ")"},
		{base + `\DefaultIcon`, "", `"` + exe + `",0`},
		{base + `\shell\open\command`, "", fileCommand(exe)},
		{classes + "." + ext + `\OpenWithProgids`, id, ""},
		{capabilities + `\FileAssociations`, "." + ext, id},
	} {
		if err := writeString(value.path, value.name, value.data); err != nil {
			return err
		}
	}
	return nil
}

func openDefaults() error {
	uri := "ms-settings:defaultapps"
	if windows.RtlGetVersion().BuildNumber >= 22000 {
		uri += "?registeredAppUser=AP%20Lite"
	}
	file, err := windows.UTF16PtrFromString(uri)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, file, nil, nil, windows.SW_SHOWNORMAL)
}

// SetDefaults registers the requested choices and opens the Windows interface
// where the signed-in user can confirm them.
func SetDefaults(formats []string) error {
	selected, err := selectedFormats(formats)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err = writeString(capabilities, "ApplicationName", appName); err != nil {
		return err
	}
	if err = writeString(capabilities, "ApplicationDescription", "Local audio and playlist player"); err != nil {
		return err
	}
	if err = writeString(capabilities, "ApplicationIcon", `"`+exe+`",0`); err != nil {
		return err
	}
	for _, ext := range supported {
		if slices.Contains(selected, ext) {
			err = registerFormat(ext, exe)
		} else {
			// Keep the ProgID and command usable for any existing user choice.
			err = removeValue(capabilities+`\FileAssociations`, "."+ext)
			if err == nil {
				err = removeValue(classes+"."+ext+`\OpenWithProgids`, "APLite."+ext)
			}
		}
		if err != nil {
			return fmt.Errorf("register .%s: %w", ext, err)
		}
	}
	if err = writeString(`Software\RegisteredApplications`, appName, capabilities); err != nil {
		return err
	}
	notifyExplorer()
	return openDefaults()
}

func removeVerb(path string) error {
	for _, key := range []string{path + `\command`, path} {
		err := registry.DeleteKey(registry.CURRENT_USER, key)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func notifyExplorer() {
	const assocChanged = 0x08000000
	changeNotify.Call(assocChanged, 0, 0, 0)
}

func SetContextMenu(enabled bool, language string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	label := "Play with AP Lite"
	if language == "zh" {
		label = "使用 AP Lite 播放"
	}
	for _, ext := range supported {
		verb := classes + `SystemFileAssociations\.` + ext + `\shell\APLite.Play`
		if enabled {
			err = writeString(verb+`\command`, "", fileCommand(exe))
			if err == nil {
				err = writeString(verb, "", label)
			}
			if err == nil {
				err = writeString(verb, "Icon", `"`+exe+`",0`)
			}
		} else {
			err = removeVerb(verb)
		}
		if err != nil {
			return fmt.Errorf("Explorer .%s: %w", ext, err)
		}
	}
	notifyExplorer()
	return nil
}
