//go:build !darwin && !windows

package platform

import "errors"

func SetDefaults(formats []string) error {
	return errors.New("file associations are available on macOS and Windows")
}

func SetContextMenu(enabled bool, language string) error {
	if enabled {
		return errors.New("the Explorer context menu is only available on Windows")
	}
	return nil
}
