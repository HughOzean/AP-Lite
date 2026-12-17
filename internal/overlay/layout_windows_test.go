package overlay

import (
	"strings"
	"testing"

	"github.com/rivo/uniseg"
	"golang.org/x/sys/windows"
)

func TestCaptionFrameIncludesTaskbar(t *testing.T) {
	// Secondary monitor left of the primary with a 48 px bottom taskbar.
	screen := windows.Rect{Left: -1600, Right: 0, Bottom: 900}
	short := captionFrame(screen, -300, 900, 540, 52)
	long := captionFrame(screen, -300, 900, 1440, 160)
	if short.Bottom != 900 || long.Bottom != 900 || long.Top != 740 || long.Right != 0 || long.Left != -1440 {
		t.Fatalf("short %+v, long %+v", short, long)
	}
	if got := captionFrame(screen, -800, 880, 1440, 1200); got.Top != 0 || got.Bottom != 900 {
		t.Fatalf("oversize caption outside screen: %+v", got)
	}
}

func TestWrapWideWordsKeepsGraphemes(t *testing.T) {
	fits := func(s string) bool { return uniseg.GraphemeClusterCount(s) <= 4 }
	got := wrapWideWords("one two\n字幕👩‍💻e\u0301字幕👩‍💻e\u0301字幕", fits)
	if got != "one two\n字幕👩‍💻e\u0301\n字幕👩‍💻e\u0301\n字幕" {
		t.Fatalf("unexpected wrapping: %q", got)
	}
	token := strings.Repeat("abcdef", 100)
	wrapped := wrapWideWords(token, fits)
	if strings.ReplaceAll(wrapped, "\n", "") != token || strings.Count(wrapped, "\n") != 149 {
		t.Fatal("long token was lost or incorrectly split")
	}
}
