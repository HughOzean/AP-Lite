package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed frontend/*.js frontend/*.html frontend/*.css
var resources embed.FS

func main() {
	if runUpdateHelper() {
		return
	}
	app := newApp()
	cwd, _ := os.Getwd()
	app.openFromOS(cwd, os.Args[1:])
	assets, err := fs.Sub(resources, "frontend")
	if err != nil {
		panic(err)
	}
	theme := windows.Dark
	appearance := mac.NSAppearanceNameDarkAqua
	if !app.settings.Dark {
		theme = windows.Light
		appearance = mac.NSAppearanceNameAqua
	}
	err = wails.Run(&options.App{
		Title: "AP Lite", Frameless: true, Width: 760, Height: 670, MinWidth: 470, MinHeight: 510,
		AssetServer: &assetserver.Options{Assets: assets}, BackgroundColour: options.NewRGB(36, 36, 36),
		Bind: []interface{}{app}, OnStartup: app.startup, OnShutdown: app.shutdown,
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true},
		Mac:         &mac.Options{Appearance: appearance, OnFileOpen: func(path string) { app.openFromOS("", []string{path}) }},
		Windows:     &windows.Options{Theme: theme, WindowClassName: "APLiteMainWindow"},
		SingleInstanceLock: &options.SingleInstanceLock{UniqueId: "65e50e4f-1086-405e-a737-94933bfca3bc", OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
			app.openFromOS(filepath.Clean(data.WorkingDirectory), data.Args)
		}},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
