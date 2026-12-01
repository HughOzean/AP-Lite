package media

import (
	"errors"
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	vttBlockBreak = regexp.MustCompile(`\n[ \t]*\n`)
	vttStamp      = regexp.MustCompile(`^(?:(\d{2,}):)?([0-5]\d):([0-5]\d)\.(\d{3})$`)
	vttTag        = regexp.MustCompile(`<[^<>\n]*>`)
)

type vttCue struct {
	start, end int64 // milliseconds
	text       string
}

func vttMillis(stamp string) (int64, bool) {
	fields := vttStamp.FindStringSubmatch(stamp)
	if fields == nil {
		return 0, false
	}
	var hours int64
	if fields[1] != "" {
		var err error
		hours, err = strconv.ParseInt(fields[1], 10, 32)
		if err != nil {
			return 0, false
		}
	}
	minutes, _ := strconv.ParseInt(fields[2], 10, 64)
	seconds, _ := strconv.ParseInt(fields[3], 10, 64)
	millis, _ := strconv.ParseInt(fields[4], 10, 64)
	return ((hours*60+minutes)*60+seconds)*1000 + millis, true
}

func parseVTTCue(block string) (vttCue, bool) {
	line, payload, _ := strings.Cut(block, "\n")
	if line == "NOTE" || strings.HasPrefix(line, "NOTE ") || strings.HasPrefix(line, "NOTE\t") ||
		line == "STYLE" || line == "REGION" {
		return vttCue{}, false
	}
	if !strings.Contains(line, "-->") { // Optional cue identifier.
		line, payload, _ = strings.Cut(payload, "\n")
	}
	start, rest, found := strings.Cut(line, "-->")
	if !found {
		return vttCue{}, false
	}
	// Positioning and alignment settings follow the end timestamp.
	end := strings.TrimSpace(rest)
	if index := strings.IndexAny(end, " \t"); index >= 0 {
		end = end[:index]
	}
	startMS, startOK := vttMillis(strings.TrimSpace(start))
	endMS, endOK := vttMillis(end)
	if !startOK || !endOK || startMS >= endMS {
		return vttCue{}, false
	}
	// Strip markup before decoding character references so escaped tags stay literal.
	plain := html.UnescapeString(vttTag.ReplaceAllString(payload, ""))
	plain = strings.Join(strings.Fields(plain), " ")
	return vttCue{startMS, endMS, plain}, plain != ""
}

func parseVTT(text string) ([]Line, error) {
	// readText normalizes line endings and removes a BOM from local files.
	text = strings.TrimPrefix(text, "\ufeff")
	header, _, _ := strings.Cut(text, "\n")
	if (header != "WEBVTT" && !strings.HasPrefix(header, "WEBVTT ") && !strings.HasPrefix(header, "WEBVTT\t")) ||
		strings.Contains(header, "-->") {
		return nil, errors.New("invalid WebVTT header")
	}

	var cues []vttCue
	// The first block contains the header and optional metadata.
	for sep := vttBlockBreak.FindStringIndex(text); sep != nil; {
		text = strings.TrimLeft(text[sep[1]:], " \t\n")
		sep = vttBlockBreak.FindStringIndex(text)
		block := text
		if sep != nil {
			block = text[:sep[0]]
		}
		if cue, ok := parseVTTCue(block); ok {
			cues = append(cues, cue)
		}
	}
	sort.SliceStable(cues, func(i, j int) bool { return cues[i].start < cues[j].start })

	// Both player surfaces have one text slot. The latest starting cue wins;
	// when it expires, resume the most recent cue that still covers that time.
	// Each cue enters and leaves the stack once, including fully obscured cues.
	lines := []Line{}
	var active []vttCue
	var shown string
	var outputBytes int
	for next := 0; next < len(cues) || len(active) > 0; {
		var at int64
		if len(active) == 0 || (next < len(cues) && cues[next].start < active[len(active)-1].end) {
			at = cues[next].start
		} else {
			at = active[len(active)-1].end
		}
		for len(active) > 0 && active[len(active)-1].end <= at {
			active = active[:len(active)-1]
		}
		for next < len(cues) && cues[next].start == at {
			active = append(active, cues[next])
			next++
		}
		current := ""
		if len(active) > 0 {
			current = active[len(active)-1].text
		}
		if current != shown {
			// A long cue interrupted many times would repeat its text in the
			// JSON sent to the player, even though all Go strings share storage.
			outputBytes += len(current)
			if outputBytes > 32<<20 {
				return nil, errors.New("WebVTT display timeline exceeds 32 MiB")
			}
			lines = append(lines, Line{Time: float64(at) / 1000, Text: current})
			shown = current
		}
	}
	return lines, nil
}
