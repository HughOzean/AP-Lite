//go:build !darwin && !windows

package overlay

import "errors"

func SetVisible(enabled bool) error {
	if enabled {
		return errors.New("desktop lyrics requires macOS or Windows")
	}
	return nil
}

func SetText(string) {}

func SetStyle(background, foreground, outline uint32, alpha uint8, shadow, stroke bool) {}
