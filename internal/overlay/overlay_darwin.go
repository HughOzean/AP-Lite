package overlay

/*
#cgo LDFLAGS: -framework AppKit
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>
int apLyricsVisible(int enabled);
void apLyricsText(const char *text);
void apLyricsStyle(uint32_t background, uint32_t foreground, uint32_t outline,
                   uint8_t alpha, bool shadow, bool stroke);
*/
import "C"

import (
	"errors"
	"unsafe"
)

func SetVisible(enabled bool) error {
	var show C.int
	if enabled {
		show = 1
	}
	if C.apLyricsVisible(show) == 0 {
		return errors.New("could not create the desktop lyrics panel")
	}
	return nil
}

func SetText(text string) {
	line := C.CString(cleanLine(text))
	defer C.free(unsafe.Pointer(line))
	C.apLyricsText(line)
}

func SetStyle(background, foreground, outline uint32, alpha uint8, shadow, stroke bool) {
	C.apLyricsStyle(C.uint32_t(background), C.uint32_t(foreground), C.uint32_t(outline),
		C.uint8_t(alpha), C.bool(shadow), C.bool(stroke))
}
