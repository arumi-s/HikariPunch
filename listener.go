package main

import (
	"fmt"
	"time"

	"github.com/go-vgo/robotgo"
	hook "github.com/robotn/gohook"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ScreenInfo 定义屏幕信息
type ScreenInfo struct {
	ID     int `json:"id"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// SetSelectedProfile 设置当前选择的配置
func (a *App) SetSelectedProfile(p Profile) {
	a.selectedProfile = &p
}

// GetNextKeyPressed 获取下一次按键键位
func (a *App) GetNextKeyPressed() string {
	if a.listenerActive {
		return ""
	}

	events := hook.Start()
	defer hook.End()

	for ev := range events {
		if ev.Kind == hook.KeyDown {
			key := string(rune(ev.Rawcode))
			return key
		}
	}

	return ""
}

// GetNextMouseClick 获取下一次鼠标点击位置
func (a *App) GetNextMouseClick() Point {
	if a.selectedScreen.Width == 0 || a.selectedScreen.Height == 0 {
		return Point{Valid: false, X: -1, Y: -1}
	}

	runtime.WindowMinimise(a.ctx)
	defer runtime.WindowUnminimise(a.ctx)

	events := hook.Start()
	defer hook.End()

	for ev := range events {
		if ev.Kind == hook.MouseDown {
			return Point{
				Valid: true,
				X:     100 * float64(int(ev.X)%a.selectedScreen.Width) / float64(a.selectedScreen.Width),
				Y:     100 * float64(int(ev.Y)%a.selectedScreen.Height) / float64(a.selectedScreen.Height),
			}
		}
	}

	return Point{Valid: false, X: -1, Y: -1}
}

// StartListener 开始全局键盘监听
func (a *App) StartListener() error {
	if a.listenerActive {
		return a.showError(fmt.Errorf("listener already active"))
	}
	if a.selectedProfile == nil {
		return a.showError(fmt.Errorf("no active profile set"))
	}

	locations := make(map[uint16]Location)
	for _, loc := range a.selectedProfile.Locations {
		if loc.Key == "" {
			continue
		}
		rawCode := ([]rune(loc.Key))[0]
		if rawCode >= 'A' && rawCode <= 'Z' {
			locations[uint16(rawCode)] = loc
		}
	}

	a.listenerActive = true
	a.stopListener = make(chan struct{})

	go func() {
		events := hook.Start()
		for ev := range events {
			select {
			case <-a.stopListener:
				hook.End()
				return
			default:
				// 我们只关心按键事件
				if ev.Kind == hook.KeyDown || ev.Kind == hook.KeyUp {
					// 检查按键是否在我们的监听列表里
					if loc, ok := locations[ev.Rawcode]; ok {
						switch ev.Kind {
						case hook.KeyDown:
							a.handleKeyDown(loc)
						case hook.KeyUp:
							a.handleKeyUp(loc)
						}
					}
				}
			}
		}
	}()

	runtime.EventsEmit(a.ctx, "listenerStateChanged", true)
	return nil
}

// StopListener 停止监听
func (a *App) StopListener() {
	if !a.listenerActive {
		return
	}

	// 停止所有正在连点的 goroutine
	a.clickerMutex.Lock()
	for _, stopChan := range a.clickers {
		close(stopChan)
	}
	a.clickers = make(map[string]chan struct{})
	a.clickerMutex.Unlock()

	close(a.stopListener)
	a.listenerActive = false
	runtime.EventsEmit(a.ctx, "listenerStateChanged", false)
}

// handleKeyDown 处理按键按下事件
func (a *App) handleKeyDown(loc Location) {
	a.clickerMutex.Lock()
	defer a.clickerMutex.Unlock()

	// 如果这个键的连点器已经在运行，则不处理 (防止键盘自身的重复事件)
	if _, running := a.clickers[loc.Key]; running {
		return
	}

	// 立即执行一次单击
	a.performClick(loc)

	// 创建一个控制器
	stopChan := make(chan struct{})
	a.clickers[loc.Key] = stopChan

	// 获取间隔
	interval := loc.Interval
	// 如果间隔为 0，则不连点（单击模式）
	if interval == 0 {
		return
	}

	// 最低间隔为 10ms
	if interval < 10 {
		interval = 10
	}

	go func() {
		ticker := time.NewTicker(time.Duration(interval) * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				a.performClick(loc)
			case <-stopChan:
				return
			}
		}
	}()
}

// handleKeyUp 处理按键抬起事件
func (a *App) handleKeyUp(loc Location) {
	a.clickerMutex.Lock()
	defer a.clickerMutex.Unlock()

	// 如果该键的连点器存在，则停止它
	if stopChan, ok := a.clickers[loc.Key]; ok {
		close(stopChan)             // 发送停止信号
		delete(a.clickers, loc.Key) // 从 map 中移除
	}
}

// performClick 执行一次点击
func (a *App) performClick(loc Location) {
	if a.selectedScreen.Width == 0 || a.selectedScreen.Height == 0 {
		return // 如果没有选中屏幕，则不执行
	}

	// 将百分比转换为绝对坐标
	x := int(loc.X / 100 * float64(a.selectedScreen.Width))
	y := int(loc.Y / 100 * float64(a.selectedScreen.Height))

	lastX, lastY := robotgo.Location()     // 保存当前位置
	robotgo.MoveClick(x, y, "left", false) // 点击坐标
	robotgo.Move(lastX, lastY)             // 回到之前的位置
}

// GetScreens 获取所有屏幕信息
func (a *App) GetScreens() []ScreenInfo {
	count := robotgo.DisplaysNum()
	screens := []ScreenInfo{}
	for i := range count {
		robotgo.DisplayID = i
		w, h := robotgo.GetScreenSize()
		screens = append(screens, ScreenInfo{ID: i, Width: w, Height: h})
	}
	return screens
}
