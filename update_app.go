package main

import (
	"aplite/internal/update"
	"context"
	"errors"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"os"
	"sync"
)

type appUpdates struct {
	mu      sync.Mutex
	manager *update.Manager
	ctx     context.Context
}

func (a *App) startUpdates(ctx context.Context) {
	a.updates.mu.Lock()
	defer a.updates.mu.Unlock()
	a.updates.ctx = ctx
	a.updates.manager = update.New(func(s update.State) { wruntime.EventsEmit(ctx, "update-state", s) })
}
func (a *App) stopUpdates() {
	a.updates.mu.Lock()
	m := a.updates.manager
	a.updates.mu.Unlock()
	if m != nil {
		m.Close()
	}
}
func (a *App) GetUpdateState() update.State {
	a.updates.mu.Lock()
	defer a.updates.mu.Unlock()
	if a.updates.manager == nil {
		return update.State{Status: "idle", Current: update.Version}
	}
	return a.updates.manager.State()
}
func (a *App) CheckForUpdate() {
	a.updates.mu.Lock()
	defer a.updates.mu.Unlock()
	if a.updates.manager != nil {
		a.updates.manager.Check()
	}
}
func (a *App) RestartToUpdate() error {
	a.updates.mu.Lock()
	m, ctx := a.updates.manager, a.updates.ctx
	a.updates.mu.Unlock()
	if m == nil {
		return errors.New("updater not ready")
	}
	if err := m.Apply(true); err != nil {
		return err
	}
	wruntime.Quit(ctx)
	return nil
}
func runUpdateHelper() bool { return update.RunHelper(os.Args[1:]) }
