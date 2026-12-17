package overlay

import (
	"sort"
	"strings"
	"unsafe"

	"github.com/rivo/uniseg"
	"golang.org/x/sys/windows"
)

// Use the same font and flags to measure and paint. DT_NOPREFIX keeps '&' literal.
const captionFlags = 0x01 | 0x10 | 0x800 // DT_CENTER | DT_WORDBREAK | DT_NOPREFIX

func measureCaption(dc uintptr, text *uint16, width int32) windows.Rect {
	box := windows.Rect{Right: width}
	const calculate = 0x400 // DT_CALCRECT
	drawText.Call(dc, uintptr(unsafe.Pointer(text)), ^uintptr(0), uintptr(unsafe.Pointer(&box)), captionFlags|calculate)
	return box
}

// DrawText expands its rectangle for words wider than the monitor. Split only
// those tokens, keeping emoji sequences and combining marks together.
func wrapWideWords(text string, fits func(string) bool) string {
	var out strings.Builder
	for _, word := range strings.Fields(text) {
		before, rest, _ := strings.Cut(text, word)
		out.WriteString(before)
		text = rest
		if fits(word) {
			out.WriteString(word)
			continue
		}
		for len(word) > 0 {
			n := fittingPrefix(word, fits)
			out.WriteString(word[:n])
			word = word[n:]
			if word != "" {
				out.WriteByte('\n')
			}
		}
	}
	out.WriteString(text)
	return out.String()
}

// Probe progressively larger runs to avoid a GDI call per character.
func fittingPrefix(word string, fits func(string) bool) int {
	g := uniseg.NewGraphemes(word)
	var ends []int
	batch := 16
	for g.Next() {
		_, right := g.Positions()
		ends = append(ends, right)
		if len(ends) < batch && right < len(word) {
			continue
		}
		if !fits(word[:right]) {
			n := sort.Search(len(ends), func(i int) bool {
				return !fits(word[:ends[i]])
			})
			return ends[max(1, n)-1]
		}
		batch *= 2
	}
	return len(word)
}

// Store the bottom center chosen by the user separately from the clamped
// rectangle. A wide cue near a screen edge must not move subsequent short cues.
func captionFrame(bounds windows.Rect, center, bottom, w, h int32) windows.Rect {
	w = min(w, bounds.Right-bounds.Left)
	h = min(h, bounds.Bottom-bounds.Top)
	x := max(bounds.Left, min(center-w/2, bounds.Right-w))
	y := max(bounds.Top, min(bottom-h, bounds.Bottom-h))
	return windows.Rect{Left: x, Top: y, Right: x + w, Bottom: y + h}
}

func layoutCaption(hwnd uintptr, text string, screen monitor) bool {
	dpi := dpiFor(hwnd)
	dc, _, _ := compatibleDC.Call(0)
	if dc == 0 {
		return false
	}
	defer deleteDC.Call(dc)
	// Grayscale antialiasing gives the layered window a single coverage mask.
	if drawing.font == 0 || drawing.dpi != dpi {
		font, _, _ := createFont.Call(uintptr(-scaled(22, dpi)), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 4, 0, uintptr(unsafe.Pointer(fontName)))
		if font == 0 {
			return false
		}
		if drawing.font != 0 {
			deleteObject.Call(drawing.font)
		}
		drawing.font, drawing.dpi = font, dpi
	}
	old, _, _ := selectObject.Call(dc, drawing.font)
	defer selectObject.Call(dc, old)

	maxWidth := (screen.bounds.Right - screen.bounds.Left) * 9 / 10
	padding := scaled(16, dpi)
	available := max(1, maxWidth-2*padding)
	line := windows.StringToUTF16Ptr(text)
	box := measureCaption(dc, line, available)
	if box.Right > available {
		text = wrapWideWords(text, func(part string) bool {
			return measureCaption(dc, windows.StringToUTF16Ptr(part), available).Right <= available
		})
		line = windows.StringToUTF16Ptr(text)
	}
	// Measure the natural width first. A wrapped paragraph gets the full width
	// so a second pass never packs it into more rows than were measured.
	natural := measureCaption(dc, line, 1<<26)
	w := min(maxWidth, max(scaled(540, dpi), natural.Right+2*padding))
	box = measureCaption(dc, line, max(1, w-2*padding))
	if box.Bottom <= 0 {
		return false
	}
	h := max(scaled(52, dpi), box.Bottom+scaled(18, dpi))
	frame := captionFrame(screen.bounds, drawing.center, drawing.bottom, w, h)
	h = frame.Bottom - frame.Top
	drawing.line = line
	drawing.textHeight = box.Bottom
	drawing.maxScroll = max(0, box.Bottom+scaled(18, dpi)-h)
	drawing.scroll = min(drawing.scroll, drawing.maxScroll)
	setWindowPos.Call(hwnd, topmost, uintptr(frame.Left), uintptr(frame.Top), uintptr(w), uintptr(h), posNoActivate)
	radius := uintptr(scaled(22, dpi))
	rgn, _, _ := roundRegion.Call(0, 0, uintptr(w+1), uintptr(h+1), radius, radius)
	if rgn != 0 {
		if ok, _, _ := setWindowRegion.Call(hwnd, rgn, 1); ok == 0 {
			deleteObject.Call(rgn)
		}
	}
	return true
}
