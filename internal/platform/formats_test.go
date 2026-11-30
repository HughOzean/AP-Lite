package platform

import (
	"slices"
	"testing"
)

func TestSelectedFormats(t *testing.T) {
	got, err := selectedFormats([]string{" .MP3 ", "mp3", "m3u8"})
	if err != nil || !slices.Equal(got, []string{"mp3", "m3u8"}) {
		t.Fatalf("normalized selection = %v, %v", got, err)
	}
	for _, input := range [][]string{nil, {"exe"}, {"wav", `mp3\shell`}, {"/tmp/test.mp3"}} {
		if got, err := selectedFormats(input); err == nil || got != nil {
			t.Fatalf("invalid selection %v returned %v, %v", input, got, err)
		}
	}
}
