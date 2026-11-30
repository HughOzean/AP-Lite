package overlay

/*
#cgo LDFLAGS: -framework AppKit
#include <stdlib.h>
int apLyricsVisible(int enabled);
void apLyricsText(const char *text);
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
