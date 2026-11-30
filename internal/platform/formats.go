package platform

import (
	"fmt"
	"slices"
	"strings"

	"aplite/internal/media"
)

var supported = strings.Fields(media.AudioFormats + " m3u8 m3u")

func SupportedFormats() []string {
	return slices.Clone(supported)
}

// Reject unexpected identifiers before building any registry path or OS request.
func selectedFormats(formats []string) ([]string, error) {
	var selected []string
	for _, raw := range formats {
		ext := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), "."))
		if !slices.Contains(supported, ext) {
			return nil, fmt.Errorf("unsupported file extension: %q", raw)
		}
		if !slices.Contains(selected, ext) {
			selected = append(selected, ext)
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("select at least one file format")
	}
	return selected, nil
}
