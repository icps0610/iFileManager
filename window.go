package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

// winState 是關閉時記住的視窗狀態（大小、位置、最大化、深淺色），下次啟動時還原。
// 存在 %LOCALAPPDATA%\iFileManager\window.json。介面設定（雙窗格、字級等）由前端存在 WebView2 的 localStorage。
type winState struct {
	Width  int  `json:"width"`
	Height int  `json:"height"`
	X      int  `json:"x"`
	Y      int  `json:"y"`
	HasPos bool `json:"hasPos"`
	Max    bool `json:"max"`
	Dark   bool `json:"dark"`
}

const (
	minWinW = 980
	minWinH = 600
)

func winStatePath() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "iFileManager", "window.json")
}

func loadWinState() winState {
	ws := winState{Width: 1440, Height: 860, Dark: true}
	p := winStatePath()
	if p == "" {
		return ws
	}
	b, err := os.ReadFile(p)
	if err != nil {
		if !os.IsNotExist(err) {
			logErr("讀取視窗狀態", err)
		}
		return ws
	}
	if err := json.Unmarshal(b, &ws); err != nil {
		logErr("解析視窗狀態", err)
		return winState{Width: 1440, Height: 860, Dark: true}
	}
	if ws.Width < minWinW {
		ws.Width = minWinW
	}
	if ws.Height < minWinH {
		ws.Height = minWinH
	}
	// 位置明顯不合理（例如外接螢幕已拔除）時不還原位置
	if ws.X < -20000 || ws.Y < -20000 || ws.X > 20000 || ws.Y > 20000 {
		ws.HasPos = false
	}
	return ws
}

func saveWinState(ws winState) {
	p := winStatePath()
	if p == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		logErr("建立設定資料夾", err)
		return
	}
	b, err := json.MarshalIndent(ws, "", "  ")
	if err != nil {
		logErr("序列化視窗狀態", err)
		return
	}
	logErr("儲存視窗狀態", os.WriteFile(p, b, 0o644))
}

// themeBg 回傳與前端主題一致的視窗底色（避免啟動或縮放時閃白／閃黑）。
func themeBg(dark bool) *options.RGBA {
	if dark {
		return &options.RGBA{R: 0x1b, G: 0x1e, B: 0x25, A: 255}
	}
	return &options.RGBA{R: 0xef, G: 0xe9, B: 0xdc, A: 255}
}

func themeOf(dark bool) windows.Theme {
	if dark {
		return windows.Dark
	}
	return windows.Light
}

// SetTheme 由前端切換深色模式時呼叫：標題列與視窗底色跟著介面一起變，並記住選擇。
func (a *App) SetTheme(dark bool) {
	a.wsMu.Lock()
	a.ws.Dark = dark
	ws := a.ws
	a.wsMu.Unlock()
	if a.ctx != nil {
		if dark {
			wr.WindowSetDarkTheme(a.ctx)
		} else {
			wr.WindowSetLightTheme(a.ctx)
		}
		bg := themeBg(dark)
		wr.WindowSetBackgroundColour(a.ctx, bg.R, bg.G, bg.B, bg.A)
	}
	saveWinState(ws)
}

// domReady：還原視窗位置後才顯示，避免視窗先出現再跳位置。
func (a *App) domReady(ctx context.Context) {
	a.wsMu.Lock()
	ws := a.ws
	a.wsMu.Unlock()
	if ws.HasPos && !ws.Max {
		wr.WindowSetPosition(ctx, ws.X, ws.Y)
		wr.WindowShow(ctx)
	}
}

// beforeClose：關閉前記下視窗大小、位置與是否最大化。
func (a *App) beforeClose(ctx context.Context) bool {
	a.wsMu.Lock()
	defer a.wsMu.Unlock()
	if !wr.WindowIsMinimised(ctx) {
		a.ws.Max = wr.WindowIsMaximised(ctx)
		if !a.ws.Max {
			a.ws.Width, a.ws.Height = wr.WindowGetSize(ctx)
			a.ws.X, a.ws.Y = wr.WindowGetPosition(ctx)
			a.ws.HasPos = true
		}
	}
	saveWinState(a.ws)
	log.Printf("[資訊] 關閉，已記住視窗狀態：%+v", a.ws)
	return false
}
