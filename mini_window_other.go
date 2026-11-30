//go:build !darwin && !windows

package main

import (
	"context"
	"errors"
)

type miniPlacement struct{}

func (*miniPlacement) change(context.Context, bool) error {
	return errors.New("mini player is available on macOS and Windows")
}
