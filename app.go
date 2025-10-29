package main

import (
	"context"
	"fmt"

	"log"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx      context.Context
	settings Settings

	// --- Profile Watcher ---
	stopWatcher chan struct{}

	// --- Listener State ---
	selectedScreen  ScreenInfo
	selectedProfile *Profile
	listenerActive  bool
	stopListener    chan struct{}
	clickers        map[string]chan struct{} // Key -> stop channel for goroutine
	clickerMutex    sync.Mutex
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		clickers: make(map[string]chan struct{}),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	// 加载设置
	settings, err := a.loadSettings()
	if err != nil {
		log.Fatalln(a.showError(fmt.Errorf("failed to load settings: %w", err)))
	}
	a.settings = settings

	// 启动文件监视器
	a.stopWatcher = make(chan struct{})
	go a.watchProfilesDir()
}

// DomReady is called after the front-end has been loaded
func (a *App) DomReady(ctx context.Context) {
	// 启动时获取主屏幕
	screens := a.GetScreens()
	if len(screens) == 0 {
		log.Fatalln(a.showError(fmt.Errorf("failed to find any screen")))
	}
	a.selectedScreen = screens[0]
}

// Shutdown is called at termination
func (a *App) Shutdown(ctx context.Context) {
	a.StopListener()
	if a.stopWatcher != nil {
		close(a.stopWatcher)
	}
}

// showError 显示错误对话框并返回错误
func (a *App) showError(err error) error {
	if err == nil {
		return nil
	}
	log.Printf("Error: %v", err)

	// 显示系统弹窗
	_, _ = runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
		Type:    runtime.ErrorDialog,
		Title:   "Error",
		Message: err.Error(),
	})
	return err
}
