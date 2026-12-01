package media

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Line struct {
	Time float64 `json:"time"`
	Text string  `json:"text"`
}

var stamp = regexp.MustCompile(`^\[(\d{1,5}):([0-5]\d)(?:[.:](\d{1,3}))?\]`)
var offsetTag = regexp.MustCompile(`(?im)^\s*\[offset:\s*([+-]?\d+)\s*\]\s*$`)

// Prefer an existing LRC, including case variants on case-sensitive volumes.
func lyricsPath(path string) (string, error) {
	base := strings.TrimSuffix(path, filepath.Ext(path))
	lrc := base + ".lrc"
	if _, err := os.Stat(lrc); !os.IsNotExist(err) {
		return lrc, err
	}
	dir := filepath.Dir(path)
	items, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	lrcName, vttName := filepath.Base(lrc), filepath.Base(base+".vtt")
	vtt := ""
	for _, item := range items {
		if item.IsDir() {
			continue
		}
		name := item.Name()
		if strings.EqualFold(name, lrcName) {
			return filepath.Join(dir, name), nil
		}
		if strings.EqualFold(name, vttName) && (vtt == "" || name == vttName) {
			vtt = filepath.Join(dir, name)
		}
	}
	return vtt, nil
}

func Lyrics(path string) ([]Line, error) {
	sidecar, err := lyricsPath(path)
	if err != nil {
		return nil, err
	}
	if sidecar == "" {
		return []Line{}, nil
	}
	txt, err := readText(sidecar)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(filepath.Ext(sidecar), ".vtt") {
		return parseVTT(txt)
	}
	result := []Line{}
	offset := 0.
	if m := offsetTag.FindStringSubmatch(txt); m != nil {
		if ms, err := strconv.ParseFloat(m[1], 64); err == nil {
			offset = ms / 1000
		}
	}
	for _, raw := range strings.Split(txt, "\n") {
		line := strings.TrimSpace(raw)
		times := []float64{}
		for {
			m := stamp.FindStringSubmatch(line)
			if m == nil {
				break
			}
			min, _ := strconv.Atoi(m[1])
			sec, _ := strconv.Atoi(m[2])
			frac, _ := strconv.ParseFloat("0."+m[3], 64)
			times = append(times, max(0, float64(min*60+sec)+frac-offset))
			line = strings.TrimLeft(line[len(m[0]):], " \t")
		}
		for _, time := range times {
			result = append(result, Line{time, strings.TrimSpace(line)})
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].Time < result[j].Time })
	return result, nil
}
