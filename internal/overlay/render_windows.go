package overlay

import (
	"image"
	"image/color"
	"image/draw"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	compatibleDC = gdi.NewProc("CreateCompatibleDC")
	deleteDC     = gdi.NewProc("DeleteDC")
	dibSection   = gdi.NewProc("CreateDIBSection")
	flushGDI     = gdi.NewProc("GdiFlush")
	updateLayer  = user.NewProc("UpdateLayeredWindow")
)

// BITMAPINFOHEADER for a top-down, uncompressed 32-bit DIB.
type bitmapHeader struct {
	size                         uint32
	width, height                int32
	planes, bitCount             uint16
	compression, imageBytes      uint32
	xPelsPerMeter, yPelsPerMeter int32
	colorsUsed, colorsImportant  uint32
}

// A Windows DIB stores premultiplied BGRA. Go's image/draw can composite
// directly into that memory when the source brushes use reversed R/B channels.
func dibBrush(rgb uint32, alpha uint8) *image.Uniform {
	return image.NewUniform(color.NRGBA{R: uint8(rgb), G: uint8(rgb >> 8), B: uint8(rgb >> 16), A: alpha})
}

func renderLayer(hwnd uintptr) bool {
	var client windows.Rect
	getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	w, h := int(client.Right), int(client.Bottom)
	if w <= 0 || h <= 0 || drawing.line == nil {
		return false
	}
	dc, _, _ := compatibleDC.Call(0)
	if dc == 0 {
		return false
	}
	defer deleteDC.Call(dc)
	header := bitmapHeader{width: int32(w), height: -int32(h), planes: 1, bitCount: 32}
	header.size = uint32(unsafe.Sizeof(header))
	var bits unsafe.Pointer
	bitmap, _, _ := dibSection.Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 {
		return false
	}
	defer deleteObject.Call(bitmap)
	oldBitmap, _, _ := selectObject.Call(dc, bitmap)
	if oldBitmap == 0 || oldBitmap == ^uintptr(0) {
		return false
	}
	defer selectObject.Call(dc, oldBitmap)

	bounds := image.Rect(0, 0, w, h)
	frame := &image.RGBA{Pix: unsafe.Slice((*byte)(bits), w*h*4), Stride: w * 4, Rect: bounds}
	clear(frame.Pix)
	oldFont, _, _ := selectObject.Call(dc, drawing.font)
	defer selectObject.Call(dc, oldFont)
	setBgMode.Call(dc, 1) // TRANSPARENT
	setTextColor.Call(dc, 0xffffff)
	dpi := dpiFor(hwnd)
	margin := scaled(16, dpi)
	client.Left += margin
	client.Right -= margin
	client.Top = max(scaled(9, dpi), (client.Bottom-drawing.textHeight)/2) - drawing.scroll
	client.Bottom = client.Top + drawing.textHeight
	drawText.Call(dc, uintptr(unsafe.Pointer(drawing.line)), ^uintptr(0), uintptr(unsafe.Pointer(&client)), captionFlags)
	flushGDI.Call() // Synchronize pending GDI writes before reading the DIB.
	mask := image.NewAlpha(bounds)
	for i := range mask.Pix {
		mask.Pix[i] = frame.Pix[4*i+1]
	}

	style := drawing.style
	draw.Draw(frame, bounds, dibBrush(style.background, style.alpha), image.Point{}, draw.Src)
	if style.shadow {
		shift := int(scaled(2, dpi))
		draw.DrawMask(frame, bounds, dibBrush(0, 170), image.Point{}, mask, image.Pt(-shift, -shift), draw.Over)
	}
	if style.stroke {
		outline := dibBrush(style.outline, 255)
		radius := int(scaled(1, dpi))
		for _, offset := range []image.Point{
			{-radius, -radius}, {0, -radius}, {radius, -radius}, {-radius, 0},
			{radius, 0}, {-radius, radius}, {0, radius}, {radius, radius},
		} {
			draw.DrawMask(frame, bounds, outline, image.Point{}, mask, offset, draw.Over)
		}
	}
	draw.DrawMask(frame, bounds, dibBrush(style.foreground, 255), image.Point{}, mask, image.Point{}, draw.Over)

	size := [2]int32{int32(w), int32(h)}
	source := [2]int32{}
	blend := [4]byte{0, 0, 255, 1} // AC_SRC_OVER, constant alpha 255, AC_SRC_ALPHA
	ok, _, _ := updateLayer.Call(hwnd, 0, 0, uintptr(unsafe.Pointer(&size)), dc,
		uintptr(unsafe.Pointer(&source)), 0, uintptr(unsafe.Pointer(&blend)), 2) // ULW_ALPHA
	return ok != 0
}
