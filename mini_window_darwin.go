package main

/*
#cgo LDFLAGS: -framework AppKit
int apliteSetMini(int enabled, int width, int height);
*/
import "C"

import (
	"context"
	"errors"
	"time"
)

type miniPlacement struct{}

func (*miniPlacement) change(ctx context.Context, enabled bool) error {
	flag := C.int(0)
	if enabled {
		flag = 1
	}
	// The window's fullscreen Space must finish closing before changing its frame.
	deadline := time.Now().Add(8 * time.Second)
	for {
		switch C.apliteSetMini(flag, miniWidth, miniHeight) {
		case 0:
			return nil
		case 1:
			return errors.New("player window is not ready")
		}
		if time.Now().After(deadline) {
			return errors.New("could not finish changing fullscreen view")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(40 * time.Millisecond):
		}
	}
}
