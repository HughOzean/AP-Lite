package main

import (
	"context"
	"errors"
	"sync"
)

const (
	miniWidth  = 475
	miniHeight = 72
)

type miniWindow struct {
	mu        sync.Mutex
	enabled   bool
	placement miniPlacement
}

// Mode changes originate in the WebView and are serialized with one another.
func (w *miniWindow) set(ctx context.Context, enabled bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.enabled == enabled {
		return nil
	}
	if ctx == nil {
		return errors.New("player window is not ready")
	}
	if err := w.placement.change(ctx, enabled); err != nil {
		return err
	}
	w.enabled = enabled
	return nil
}
