package main

import (
	"embed"
	"fmt"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func printError(err error) {
	if err != nil {
		fmt.Println(err)
	}
}

func main() {
	initLog()
	app := NewApp()
	ws := loadWinState()
	app.ws = ws
	startState := options.Normal
	if ws.Max {
		startState = options.Maximised
	}

	err := wails.Run(&options.App{
		Title:            "iFileManager",
		Width:            ws.Width,
		Height:           ws.Height,
		MinWidth:         980,
		MinHeight:        600,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: themeBg(ws.Dark),
		WindowStartState: startState,
		StartHidden:      ws.HasPos && !ws.Max, // 有記住位置時先隱藏，domReady 移到原位置後再顯示
		Windows:          &windows.Options{Theme: themeOf(ws.Dark)},
		OnStartup:        app.startup,
		OnDomReady:       app.domReady,
		OnBeforeClose:    app.beforeClose,
		Bind:             []interface{}{app},
	})
	if err != nil {
		printError(err)
		logErr("啟動", err)
		showFatal("無法啟動 iFileManager：\n" + err.Error() + "\n\n若訊息與 WebView2 有關，請安裝 Microsoft Edge WebView2 Runtime。")
	}
}
