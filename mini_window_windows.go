package main

import (
	"context"
	"fmt"
	"os"
	"unsafe"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

var (
	miniUser32       = windows.NewLazySystemDLL("user32.dll")
	findPlayerWindow = miniUser32.NewProc("FindWindowW")
	playerWindowPID  = miniUser32.NewProc("GetWindowThreadProcessId")
	getPlacement     = miniUser32.NewProc("GetWindowPlacement")
	setPlacement     = miniUser32.NewProc("SetWindowPlacement")
	getStyle         = miniUser32.NewProc("GetWindowLongW")
	setStyle         = miniUser32.NewProc("SetWindowLongW")
	applyFrame       = miniUser32.NewProc("SetWindowPos")
)

// WINDOWPLACEMENT retains the monitor's work-area coordinates and the restore
// rectangle of a maximized window. SetWindowPlacement also handles a removed display.
type windowPlacement struct {
	Length, Flags, ShowCmd   uint32
	MinPosition, MaxPosition [2]int32
	NormalRect               [4]int32
}

type miniPlacement struct {
	normal, compact windowPlacement
	normalStyle     uint32
	wasFullscreen   bool
}

func mainPlayerHandle() (uintptr, error) {
	class, _ := windows.UTF16PtrFromString("APLiteMainWindow")
	h, _, err := findPlayerWindow.Call(uintptr(unsafe.Pointer(class)), 0)
	if h == 0 {
		return 0, fmt.Errorf("locate player window: %w", err)
	}
	var pid uint32
	playerWindowPID.Call(h, uintptr(unsafe.Pointer(&pid)))
	if pid != uint32(os.Getpid()) {
		return 0, fmt.Errorf("player window belongs to a different process")
	}
	return h, nil
}

func readPlacement(h uintptr) (windowPlacement, error) {
	var p windowPlacement
	p.Length = uint32(unsafe.Sizeof(p))
	ok, _, err := getPlacement.Call(h, uintptr(unsafe.Pointer(&p)))
	if ok == 0 {
		return p, fmt.Errorf("read player bounds: %w", err)
	}
	return p, nil
}

func writePlacement(h uintptr, p windowPlacement) error {
	ok, _, err := setPlacement.Call(h, uintptr(unsafe.Pointer(&p)))
	if ok == 0 {
		return fmt.Errorf("restore player bounds: %w", err)
	}
	return nil
}

// GWL_STYLE is a 32-bit value on both Win32 and Win64. Disabling the sizing
// frame and maximize box in compact mode also disables Aero Snap resizing.
const styleIndex = ^uintptr(15)
const sizingBits = 0x00040000 | 0x00010000 // WS_THICKFRAME | WS_MAXIMIZEBOX
func windowStyle(h uintptr) uint32 {
	style, _, _ := getStyle.Call(h, styleIndex)
	return uint32(style)
}
func applySizingBits(h uintptr, bits uint32) {
	style := windowStyle(h)
	setStyle.Call(h, styleIndex, uintptr(style&^sizingBits|bits))
	const flags = 0x1 | 0x2 | 0x4 | 0x10 | 0x20 // NOSIZE | NOMOVE | NOZORDER | NOACTIVATE | FRAMECHANGED
	applyFrame.Call(h, 0, 0, 0, 0, 0, flags)
}

func (p *miniPlacement) change(ctx context.Context, enabled bool) error {
	h, err := mainPlayerHandle()
	if err != nil {
		return err
	}
	if enabled {
		p.wasFullscreen = wruntime.WindowIsFullscreen(ctx) && !wruntime.WindowIsMaximised(ctx)
		if p.wasFullscreen {
			wruntime.WindowUnfullscreen(ctx)
		}
		p.normal, err = readPlacement(h)
		if err != nil {
			return err
		}
		if wruntime.WindowIsMaximised(ctx) {
			wruntime.WindowUnmaximise(ctx)
		}
		p.normalStyle = windowStyle(h)
		wruntime.WindowSetMinSize(ctx, 0, 0)
		if p.compact.Length != 0 {
			if err = writePlacement(h, p.compact); err != nil {
				wruntime.WindowSetMinSize(ctx, 470, 510)
				_ = writePlacement(h, p.normal)
				return err
			}
		}
		applySizingBits(h, 0)
		wruntime.WindowSetSize(ctx, miniWidth, miniHeight)
		wruntime.WindowSetMinSize(ctx, miniWidth, miniHeight)
		wruntime.WindowSetMaxSize(ctx, miniWidth, miniHeight)
		return nil
	}

	p.compact, err = readPlacement(h)
	if err != nil {
		return err
	}
	wruntime.WindowSetMaxSize(ctx, 0, 0)
	wruntime.WindowSetMinSize(ctx, 0, 0)
	applySizingBits(h, p.normalStyle&sizingBits)
	if err = writePlacement(h, p.normal); err != nil {
		applySizingBits(h, 0)
		wruntime.WindowSetMinSize(ctx, miniWidth, miniHeight)
		wruntime.WindowSetMaxSize(ctx, miniWidth, miniHeight)
		return err
	}
	wruntime.WindowSetMinSize(ctx, 470, 510)
	if p.wasFullscreen {
		wruntime.WindowFullscreen(ctx)
	}
	return nil
}
