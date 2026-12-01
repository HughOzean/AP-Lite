package main

import (
	"strconv"

	"aplite/internal/overlay"
)

type SubtitleStyle struct {
	Background string `json:"background"`
	Opacity    int    `json:"opacity"` // percent; zero is a fully transparent background
	Foreground string `json:"foreground"`
	Shadow     bool   `json:"shadow"`
	Stroke     bool   `json:"stroke"`
	Outline    string `json:"outline"`
}

var defaultSubtitleStyle = SubtitleStyle{
	Background: "#29292a", Opacity: 92, Foreground: "#efb585", Outline: "#171717",
}

func subtitleRGB(value string) (uint32, bool) {
	if len(value) != 7 || value[0] != '#' {
		return 0, false
	}
	rgb, err := strconv.ParseUint(value[1:], 16, 24)
	return uint32(rgb), err == nil
}

func (s SubtitleStyle) valid() bool {
	_, bg := subtitleRGB(s.Background)
	_, fg := subtitleRGB(s.Foreground)
	_, outline := subtitleRGB(s.Outline)
	return bg && fg && outline && s.Opacity >= 0 && s.Opacity <= 100
}

func (s SubtitleStyle) apply() {
	background, _ := subtitleRGB(s.Background)
	foreground, _ := subtitleRGB(s.Foreground)
	outline, _ := subtitleRGB(s.Outline)
	overlay.SetStyle(background, foreground, outline, uint8((s.Opacity*255+50)/100), s.Shadow, s.Stroke)
}
