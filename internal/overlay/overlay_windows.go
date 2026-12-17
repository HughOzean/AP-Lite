package overlay

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user              = windows.NewLazySystemDLL("user32.dll")
	gdi               = windows.NewLazySystemDLL("gdi32.dll")
	moduleHandle      = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW")
	registerClass     = user.NewProc("RegisterClassExW")
	createWindow      = user.NewProc("CreateWindowExW")
	defaultProc       = user.NewProc("DefWindowProcW")
	getMessage        = user.NewProc("GetMessageW")
	dispatchMessage   = user.NewProc("DispatchMessageW")
	postMessage       = user.NewProc("PostMessageW")
	setTimer          = user.NewProc("SetTimer")
	killTimer         = user.NewProc("KillTimer")
	getWindow         = user.NewProc("GetWindow")
	getCursorPos      = user.NewProc("GetCursorPos")
	setWindowPos      = user.NewProc("SetWindowPos")
	showWindow        = user.NewProc("ShowWindow")
	getForeground     = user.NewProc("GetForegroundWindow")
	monitorFromWindow = user.NewProc("MonitorFromWindow")
	monitorInfo       = user.NewProc("GetMonitorInfoW")
	getWindowRect     = user.NewProc("GetWindowRect")
	getClientRect     = user.NewProc("GetClientRect")
	getDPI            = user.NewProc("GetDpiForWindow")
	setWindowRegion   = user.NewProc("SetWindowRgn")
	loadCursor        = user.NewProc("LoadCursorW")
	drawText          = user.NewProc("DrawTextW")
	roundRegion       = gdi.NewProc("CreateRoundRectRgn")
	createFont        = gdi.NewProc("CreateFontW")
	selectObject      = gdi.NewProc("SelectObject")
	deleteObject      = gdi.NewProc("DeleteObject")
	setTextColor      = gdi.NewProc("SetTextColor")
	setBgMode         = gdi.NewProc("SetBkMode")
)

const (
	wmEraseBackground = 0x0014
	wmMouseActivate   = 0x0021
	wmDisplayChange   = 0x007e
	wmNCHitTest       = 0x0084
	wmDPIChanged      = 0x02e0
	wmTimer           = 0x0113
	wmMoving          = 0x0216
	wmEnterSizeMove   = 0x0231
	wmExitSizeMove    = 0x0232
	wmMouseWheel      = 0x020a
	wmUpdateLine      = 0x8001 // WM_APP + 1

	exTopmost    = 0x00000008
	exToolWindow = 0x00000080
	exLayered    = 0x00080000
	exNoActivate = 0x08000000
	wsPopup      = 0x80000000

	posNoSize     = 0x0001
	posNoMove     = 0x0002
	posNoActivate = 0x0010
	posShow       = 0x0040
	topmost       = ^uintptr(0) // HWND_TOPMOST
)

type windowClass struct {
	size, style                        uint32
	procedure                          uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menuName, className                *uint16
	smallIcon                          uintptr
}

type message struct {
	hwnd           uintptr
	id             uint32
	wparam, lparam uintptr
	time           uint32
	x, y           int32
	private        uint32
}

type monitor struct {
	size         uint32
	bounds, work windows.Rect
	flags        uint32
}

type windowsCaptionStyle struct {
	background, foreground, outline uint32
	alpha                           uint8
	shadow, stroke                  bool
}

type overlayRequest struct {
	sync.Mutex
	enabled bool
	line    string
	hwnd    uintptr
	style   windowsCaptionStyle
}

var desired = overlayRequest{style: windowsCaptionStyle{background: 0x29292a, foreground: 0xefb585, alpha: 237}}

// Only the window's message-loop thread accesses these GDI resources.
var drawing struct {
	line                               *uint16
	text                               string
	dpi, textHeight, scroll, maxScroll int32
	center, bottom                     int32
	dragOffset                         [2]int32
	moving                             bool
	font                               uintptr
	style                              windowsCaptionStyle
	visible                            bool
}

func SetVisible(enabled bool) error {
	desired.Lock()
	defer desired.Unlock()
	if enabled && desired.hwnd == 0 {
		type result struct {
			hwnd uintptr
			err  error
		}
		ready := make(chan result, 1)
		go func() {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			hwnd, err := newLyricsWindow()
			ready <- result{hwnd, err}
			if err != nil {
				return
			}
			var msg message
			for {
				n, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
				if int32(n) <= 0 {
					return
				}
				dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
			}
		}()
		r := <-ready
		if r.err != nil {
			return r.err
		}
		desired.hwnd = r.hwnd
	}
	desired.enabled = enabled
	if desired.hwnd != 0 {
		if ok, _, err := postMessage.Call(desired.hwnd, wmUpdateLine, 0, 0); ok == 0 {
			return err
		}
	}
	return nil
}

func SetText(text string) {
	line := cleanLine(text)
	desired.Lock()
	defer desired.Unlock()
	if line == desired.line {
		return
	}
	desired.line = line
	if desired.enabled && desired.hwnd != 0 {
		postMessage.Call(desired.hwnd, wmUpdateLine, 0, 0)
	}
}

func SetStyle(background, foreground, outline uint32, alpha uint8, shadow, stroke bool) {
	desired.Lock()
	defer desired.Unlock()
	style := windowsCaptionStyle{background, foreground, outline, alpha, shadow, stroke}
	if desired.style == style {
		return
	}
	desired.style = style
	if desired.enabled && desired.hwnd != 0 {
		postMessage.Call(desired.hwnd, wmUpdateLine, 0, 0)
	}
}

var (
	className = windows.StringToUTF16Ptr("APLite.Lyrics.Panel")
	title     = windows.StringToUTF16Ptr("AP Lite Lyrics")
	fontName  = windows.StringToUTF16Ptr("Segoe UI")
	procedure = windows.NewCallback(windowProc)
)

func newLyricsWindow() (uintptr, error) {
	// WM_NCHITTEST returning HTCAPTION gives this nonactivating popup the
	// standard system drag loop, including moving between monitors.
	instance, _, _ := moduleHandle.Call(0)
	cursor, _, _ := loadCursor.Call(0, 32646) // IDC_SIZEALL
	class := windowClass{procedure: procedure, instance: instance, cursor: cursor, className: className}
	class.size = uint32(unsafe.Sizeof(class))
	atom, _, err := registerClass.Call(uintptr(unsafe.Pointer(&class)))
	if atom == 0 && err != windows.ERROR_CLASS_ALREADY_EXISTS {
		return 0, fmt.Errorf("register lyrics panel: %w", err)
	}
	foreground, _, _ := getForeground.Call()
	work := screenFor(foreground).work
	dpi := dpiFor(foreground)
	w, h := min(scaled(540, dpi), work.Right-work.Left), scaled(52, dpi)
	drawing.center = work.Left + (work.Right-work.Left)/2
	drawing.bottom = work.Bottom - scaled(48, dpi)
	x, y := drawing.center-w/2, drawing.bottom-h
	hwnd, _, err := createWindow.Call(exTopmost|exToolWindow|exLayered|exNoActivate,
		uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)), wsPopup, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, instance, 0)
	if hwnd == 0 {
		return 0, fmt.Errorf("create lyrics panel: %w", err)
	}
	return hwnd, nil
}

func dpiFor(hwnd uintptr) int32 {
	if hwnd != 0 && getDPI.Find() == nil {
		if dpi, _, _ := getDPI.Call(hwnd); dpi != 0 {
			return int32(dpi)
		}
	}
	return 96
}

func screenFor(hwnd uintptr) monitor {
	hmon, _, _ := monitorFromWindow.Call(hwnd, 2) // MONITOR_DEFAULTTONEAREST
	var info monitor
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := monitorInfo.Call(hmon, uintptr(unsafe.Pointer(&info))); ok != 0 {
		return info
	}
	fallback := windows.Rect{Right: 800, Bottom: 600}
	return monitor{bounds: fallback, work: fallback}
}

func scaled(dip, dpi int32) int32 { return (dip*dpi + 48) / 96 }

func windowFrame(hwnd uintptr) windows.Rect {
	var frame windows.Rect
	getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&frame)))
	return frame
}

const taskbarTimer = 1

// Explorer can reorder its own topmost taskbar. Only check the stacking
// order while a visible caption actually extends outside the work area.
func watchTaskbar(hwnd uintptr, work windows.Rect) {
	frame := windowFrame(hwnd)
	if frame.Bottom > work.Bottom || frame.Top < work.Top || frame.Left < work.Left || frame.Right > work.Right {
		setTimer.Call(hwnd, taskbarTimer, 750, 0)
	} else {
		killTimer.Call(hwnd, taskbarTimer)
	}
}

func rememberPosition(hwnd uintptr) {
	frame := windowFrame(hwnd)
	drawing.center = frame.Left + (frame.Right-frame.Left)/2
	drawing.bottom = frame.Bottom
}

func refresh(hwnd uintptr) {
	desired.Lock()
	line, visible := desired.line, desired.enabled && desired.line != ""
	drawing.style = desired.style
	desired.Unlock()
	if drawing.moving && visible {
		// Defer resizing until the native drag loop releases the cursor.
		return
	}
	if line != drawing.text {
		drawing.text = line
		drawing.scroll = 0
	}
	screen := screenFor(hwnd)
	if !visible || !layoutCaption(hwnd, line, screen) || !renderLayer(hwnd) {
		killTimer.Call(hwnd, taskbarTimer)
		if drawing.visible {
			showWindow.Call(hwnd, 0)
		}
		drawing.visible = false
		return
	}
	watchTaskbar(hwnd, screen.work)
	if !drawing.visible {
		setWindowPos.Call(hwnd, topmost, 0, 0, 0, 0, posNoMove|posNoSize|posNoActivate|posShow)
		drawing.visible = true
	}
}

func windowProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmUpdateLine:
		refresh(hwnd)
		return 0
	case wmEraseBackground:
		return 1
	case wmNCHitTest:
		return 2 // HTCAPTION
	case wmMouseActivate:
		return 3 // MA_NOACTIVATE
	case wmEnterSizeMove:
		frame := windowFrame(hwnd)
		getCursorPos.Call(uintptr(unsafe.Pointer(&drawing.dragOffset)))
		drawing.dragOffset[0] -= frame.Left
		drawing.dragOffset[1] -= frame.Top
		drawing.moving = true
		return 0
	case wmMoving:
		// Follow the pointer even across the work-area edge at the taskbar.
		var point [2]int32
		if ok, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&point))); drawing.moving && ok != 0 {
			rect := *(**windows.Rect)(unsafe.Pointer(&lparam))
			w, h := rect.Right-rect.Left, rect.Bottom-rect.Top
			rect.Left, rect.Top = point[0]-drawing.dragOffset[0], point[1]-drawing.dragOffset[1]
			rect.Right, rect.Bottom = rect.Left+w, rect.Top+h
			return 1
		}
	case wmExitSizeMove:
		drawing.moving = false
		rememberPosition(hwnd)
		postMessage.Call(hwnd, wmUpdateLine, 0, 0)
		return 0
	case wmDPIChanged:
		suggested := *(**windows.Rect)(unsafe.Pointer(&lparam))
		setWindowPos.Call(hwnd, topmost, uintptr(suggested.Left), uintptr(suggested.Top),
			uintptr(suggested.Right-suggested.Left), uintptr(suggested.Bottom-suggested.Top), posNoActivate)
		rememberPosition(hwnd)
		postMessage.Call(hwnd, wmUpdateLine, 0, 0)
		return 0
	case wmDisplayChange:
		postMessage.Call(hwnd, wmUpdateLine, 0, 0)
		return 0
	case wmTimer:
		if wparam == taskbarTimer && drawing.visible && !drawing.moving {
			if above, _, _ := getWindow.Call(hwnd, 3); above != 0 { // GW_HWNDPREV
				setWindowPos.Call(hwnd, topmost, 0, 0, 0, 0, posNoMove|posNoSize|posNoActivate)
			}
		}
		return 0
	case wmMouseWheel:
		if drawing.maxScroll > 0 {
			delta := int32(int16(wparam >> 16))
			drawing.scroll = max(0, min(drawing.maxScroll, drawing.scroll-delta*scaled(48, drawing.dpi)/120))
			renderLayer(hwnd)
			return 0
		}
	}
	r, _, _ := defaultProc.Call(hwnd, msg, wparam, lparam)
	return r
}
