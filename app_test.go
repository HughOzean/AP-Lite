package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestColdStartHandoff(t *testing.T) {
	app := new(App)
	base := t.TempDir()
	app.openFromOS(base, []string{"-psn_0_42", "相册.m3u8", "track.wav"})
	want := []string{filepath.Join(base, "相册.m3u8"), filepath.Join(base, "track.wav")}
	if got := app.PendingPaths(); !reflect.DeepEqual(got, want) {
		t.Fatalf("cold start paths: %v", got)
	}
	if len(app.PendingPaths()) != 0 {
		t.Fatal("drained paths delivered twice")
	}
}
func TestPreferencesRoundTrip(t *testing.T) {
	// Isolate the platform-specific config location from the real user profile.
	temp := t.TempDir()
	t.Setenv("HOME", temp)
	t.Setenv("AppData", temp)
	t.Setenv("XDG_CONFIG_HOME", temp)
	app := newApp()
	s := app.GetSettings()
	s.AutoFolder = true
	s.Dark = false
	s.Language = "en"
	s.Volume = 0
	s.SubtitleStyle = SubtitleStyle{Background: "#0011AA", Opacity: 0, Foreground: "#ddeeff", Shadow: true, Stroke: true, Outline: "#000000"}
	s.Formats = []string{}
	if _, err := app.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	if got := newApp().GetSettings(); !reflect.DeepEqual(got, s) {
		t.Fatalf("loaded preferences %+v", got)
	}
	s.Volume = 3
	if _, err := app.SaveSettings(s); err == nil {
		t.Fatal("accepted invalid volume")
	}
	path, err := settingsPath()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestLegacySubtitlePreferences(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("HOME", temp)
	t.Setenv("AppData", temp)
	t.Setenv("XDG_CONFIG_HOME", temp)
	path, err := settingsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"language":"en","volume":0.25}`), 0600); err != nil {
		t.Fatal(err)
	}
	app := newApp()
	s := app.GetSettings()
	if s.Language != "en" || s.Volume != .25 || s.SubtitleStyle != defaultSubtitleStyle {
		t.Fatalf("legacy preferences: %+v", s)
	}
	s.SubtitleStyle.Opacity = 101
	if _, err := app.SaveSettings(s); err == nil {
		t.Fatal("invalid opacity accepted")
	}
	s.SubtitleStyle.Opacity = 100
	s.SubtitleStyle.Foreground = "#zzbbbb"
	if _, err := app.SaveSettings(s); err == nil {
		t.Fatal("invalid color accepted")
	}
}
