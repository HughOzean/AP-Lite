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

func Lyrics(path string) ([]Line, error) {
	expected := strings.TrimSuffix(path, filepath.Ext(path)) + ".lrc"
	if _, err := os.Stat(expected); os.IsNotExist(err) {
		dir := filepath.Dir(path)
		items, e := os.ReadDir(dir)
		if e != nil {
			return nil, e
		}
		match := ""
		for _, item := range items {
			if !item.IsDir() && strings.EqualFold(item.Name(), filepath.Base(expected)) {
				match = filepath.Join(dir, item.Name())
				break
			}
		}
		if match == "" {
			return []Line{}, nil
		}
		expected = match
	}
	txt, err := readText(expected)
	if err != nil {
		return nil, err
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
