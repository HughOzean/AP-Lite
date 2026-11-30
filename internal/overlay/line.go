// Package overlay displays the current timed lyric in a floating desktop window.
package overlay

import "strings"

var breaks = strings.NewReplacer("\x00", "", "\r\n", " ", "\r", " ", "\n", " ", "\u2028", " ", "\u2029", " ")

func cleanLine(s string) string {
	return strings.TrimSpace(breaks.Replace(s))
}
