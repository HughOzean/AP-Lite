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
	setWindowPos      = user.NewProc("SetWindowPos")
	showWindow        = user.NewProc("ShowWindow")
	destroyWindow     = user.NewProc("DestroyWindow")
	layeredAlpha      = user.NewProc("SetLayeredWindowAttributes")
	getForeground     = user.NewProc("GetForegroundWindow")
	monitorFromWindow = user.NewProc("MonitorFromWindow")
	monitorInfo       = user.NewProc("GetMonitorInfoW")
	getWindowRect     = user.NewProc("GetWindowRect")
	getClientRect     = user.NewProc("GetClientRect")
	getDPI            = user.NewProc("GetDpiForWindow")
	setWindowRegion   = user.NewProc("SetWindowRgn")
	loadCursor        = user.NewProc("LoadCursorW")
	invalidate        = user.NewProc("InvalidateRect")
	beginPaint        = user.NewProc("BeginPaint")
	endPaint          = user.NewProc("EndPaint")
	drawText          = user.NewProc("DrawTextW")
	fillRect          = user.NewProc("FillRect")
	roundRegion       = gdi.NewProc("CreateRoundRectRgn")
	stockObject       = gdi.NewProc("GetStockObject")
	setBrushColor     = gdi.NewProc("SetDCBrushColor")
	createFont        = gdi.NewProc("CreateFontW")
	selectObject      = gdi.NewProc("SelectObject")
	deleteObject      = gdi.NewProc("DeleteObject")
	setTextColor      = gdi.NewProc("SetTextColor")
	setBgMode         = gdi.NewProc("SetBkMode")
)

const (
	wmPaint           = 0x000f
	wmEraseBackground = 0x0014
	wmMouseActivate   = 0x0021
	wmDisplayChange   = 0x007e
	wmNCHitTest       = 0x0084
	wmDPIChanged      = 0x02e0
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

type paintStruct struct {
	dc              uintptr
	erase           int32
	rect            windows.Rect
	restore, update int32
	reserved        [32]byte
}

var desired struct {
	sync.Mutex
	enabled bool
	line    string
	hwnd    uintptr
}

// Only the window's message-loop thread accesses these GDI resources.
var drawing struct {
	line    *uint16
	font    uintptr
	visible bool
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
	work := workArea(foreground)
	w, h := dimensions(work, dpiFor(foreground))
	x, y := work.Left+(work.Right-work.Left-w)/2, work.Bottom-h-48
	hwnd, _, err := createWindow.Call(exTopmost|exToolWindow|exLayered|exNoActivate,
		uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)), wsPopup, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, instance, 0)
	if hwnd == 0 {
		return 0, fmt.Errorf("create lyrics panel: %w", err)
	}
	if ok, _, err := layeredAlpha.Call(hwnd, 0, 237, 2); ok == 0 {
		destroyWindow.Call(hwnd)
		return 0, fmt.Errorf("initialize lyrics panel: %w", err)
	}
	arrange(hwnd, dpiFor(hwnd), true, nil)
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

func workArea(hwnd uintptr) windows.Rect {
	hmon, _, _ := monitorFromWindow.Call(hwnd, 2) // MONITOR_DEFAULTTONEAREST
	var info monitor
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := monitorInfo.Call(hmon, uintptr(unsafe.Pointer(&info))); ok != 0 {
		return info.work
	}
	return windows.Rect{Right: 800, Bottom: 600}
}

func scaled(dip, dpi int32) int32 { return (dip*dpi + 48) / 96 }
func dimensions(work windows.Rect, dpi int32) (int32, int32) {
	return min(scaled(540, dpi), max(1, work.Right-work.Left-scaled(24, dpi))), scaled(52, dpi)
}

func arrange(hwnd uintptr, dpi int32, initial bool, suggested *windows.Rect) {
	work := workArea(hwnd)
	w, h := dimensions(work, dpi)
	var frame windows.Rect
	getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&frame)))
	x := max(work.Left, min(frame.Left, work.Right-w))
	y := max(work.Top, min(frame.Top, work.Bottom-h))
	if initial {
		x = work.Left + (work.Right-work.Left-w)/2
		y = max(work.Top, work.Bottom-h-scaled(48, dpi))
	}
	// Windows provides the destination monitor's correctly scaled frame during
	// a cross-monitor drag, before GetWindowRect reflects the new location.
	if suggested != nil {
		x, y = suggested.Left, suggested.Top
		w, h = suggested.Right-x, suggested.Bottom-y
	}
	setWindowPos.Call(hwnd, topmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), posNoActivate)
	radius := uintptr(scaled(22, dpi))
	rgn, _, _ := roundRegion.Call(0, 0, uintptr(w+1), uintptr(h+1), radius, radius)
	if rgn != 0 {
		// The system takes ownership of a successfully assigned region.
		if ok, _, _ := setWindowRegion.Call(hwnd, rgn, 1); ok == 0 {
			deleteObject.Call(rgn)
		}
	}
	font, _, _ := createFont.Call(uintptr(-scaled(22, dpi)), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(fontName)))
	if font != 0 {
		if drawing.font != 0 {
			deleteObject.Call(drawing.font)
		}
		drawing.font = font
	}
	invalidate.Call(hwnd, 0, 0)
}

func refresh(hwnd uintptr) {
	desired.Lock()
	line, visible := desired.line, desired.enabled && desired.line != ""
	desired.Unlock()
	if !visible {
		if drawing.visible {
			showWindow.Call(hwnd, 0)
		}
		drawing.visible = false
		return
	}
	drawing.line, _ = windows.UTF16PtrFromString(line)
	invalidate.Call(hwnd, 0, 0)
	if !drawing.visible {
		setWindowPos.Call(hwnd, topmost, 0, 0, 0, 0, posNoMove|posNoSize|posNoActivate|posShow)
		drawing.visible = true
	}
}

func paint(hwnd uintptr) {
	var ps paintStruct
	dc, _, _ := beginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if dc == 0 {
		return
	}
	defer endPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	var rect windows.Rect
	getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	brush, _, _ := stockObject.Call(18) // DC_BRUSH
	setBrushColor.Call(dc, 0x2a2929)
	fillRect.Call(dc, uintptr(unsafe.Pointer(&rect)), brush)
	if drawing.line == nil {
		return
	}
	old, _, _ := selectObject.Call(dc, drawing.font)
	defer selectObject.Call(dc, old)
	setTextColor.Call(dc, 0x85b5ef) // COLORREF in BGR order
	setBgMode.Call(dc, 1)
	margin := scaled(16, dpiFor(hwnd))
	rect.Left += margin
	rect.Right -= margin
	// Center a single line, keeping ampersands literal and clipping at a glyph boundary.
	const flags = 0x01 | 0x04 | 0x20 | 0x800 | 0x8000 // CENTER, VCENTER, SINGLELINE, NOPREFIX, END_ELLIPSIS
	drawText.Call(dc, uintptr(unsafe.Pointer(drawing.line)), ^uintptr(0), uintptr(unsafe.Pointer(&rect)), flags)
}

func windowProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmUpdateLine:
		refresh(hwnd)
		return 0
	case wmPaint:
		paint(hwnd)
		return 0
	case wmEraseBackground:
		return 1
	case wmNCHitTest:
		return 2 // HTCAPTION
	case wmMouseActivate:
		return 3 // MA_NOACTIVATE
	case wmDPIChanged:
		suggested := *(**windows.Rect)(unsafe.Pointer(&lparam))
		arrange(hwnd, int32(wparam&0xffff), false, suggested)
		return 0
	case wmDisplayChange:
		arrange(hwnd, dpiFor(hwnd), false, nil)
		return 0
	}
	r, _, _ := defaultProc.Call(hwnd, msg, wparam, lparam)
	return r
}
