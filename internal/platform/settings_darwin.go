package platform

/*
#cgo LDFLAGS: -framework AppKit -framework UniformTypeIdentifiers
#include <stdlib.h>
char *apliteSetDefault(const char *extension);
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// Wails calls bound methods on worker goroutines, leaving the main Cocoa loop
// free to present the user's system confirmation and deliver its completion.
func SetDefaults(formats []string) error {
	selected, err := selectedFormats(formats)
	if err != nil {
		return err
	}
	for _, format := range selected {
		ext := C.CString(format)
		result := C.apliteSetDefault(ext)
		C.free(unsafe.Pointer(ext))
		if result != nil {
			message := C.GoString(result)
			C.free(unsafe.Pointer(result))
			return fmt.Errorf(".%s: %s", format, message)
		}
	}
	return nil
}

func SetContextMenu(enabled bool, language string) error {
	if enabled {
		return fmt.Errorf("the Explorer context menu is only available on Windows")
	}
	return nil
}
