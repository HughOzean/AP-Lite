// Package overlay displays the current timed lyric in a floating desktop window.
package overlay

import "strings"

var breaks = strings.NewReplacer("\x00", "", "\r\n", "\n", "\r", "\n", "\u2028", "\n", "\u2029", "\n", "\t", " ")

func cleanLine(s string) string {
	return strings.TrimSpace(breaks.Replace(s))
}
