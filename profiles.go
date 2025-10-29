package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"

	"github.com/fsnotify/fsnotify"
	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	ProfilesDir = "profiles"
)

// Location 定义一个点位
type Location struct {
	Name     string  `json:"name"`     // 可选的名称
	X        float64 `json:"x"`        // X-坐标 (0.0 to 100.0)
	Y        float64 `json:"y"`        // Y-坐标 (0.0 to 100.0)
	Key      string  `json:"key"`      // 触发键 (大写, e.g., "A")
	Interval int     `json:"interval"` // 连点间隔 (ms)
}

// Point 用于前端交互的点位数据
type Point struct {
	Valid bool    `json:"valid"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
}

// Profile 定义一个配置
type Profile struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Locations []Location `json:"locations"`
}

// GetProfiles 从目录加载所有配置
func (a *App) GetProfiles() []Profile {
	profiles := []Profile{}
	profilesDir := a.settings.ProfilesDir

	files, err := os.ReadDir(profilesDir)
	if err != nil {
		a.showError(fmt.Errorf("failed to read profiles directory: %w", err))
		return profiles
	}

	for _, file := range files {
		if !file.IsDir() {
			if id, ok := strings.CutSuffix(file.Name(), ".json"); ok {
				filePath := filepath.Join(profilesDir, file.Name())
				data, err := os.ReadFile(filePath)
				if err != nil {
					log.Printf("Error reading profile %s: %v", file.Name(), err)
					continue
				}
				var p Profile
				if err := json.Unmarshal(data, &p); err != nil {
					log.Printf("Error unmarshalling profile %s: %v", file.Name(), err)
					continue
				}
				p.ID = id
				profiles = append(profiles, p)
			}
		}
	}
	return profiles
}

// NewProfile 创建一个新的配置
func (a *App) NewProfile() Profile {
	id := uuid.NewString()
	p := Profile{
		ID:        id,
		Name:      "Profile #" + id[:8],
		Locations: []Location{},
	}

	if err := a.SaveProfile(p); err != nil {
		// Error already shown by SaveProfile
		return Profile{}
	}
	return p
}

// SaveProfile 保存一个配置到 JSON 文件
func (a *App) SaveProfile(p Profile) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return a.showError(fmt.Errorf("failed to marshal profile: %w", err))
	}

	filePath := filepath.Join(a.settings.ProfilesDir, p.ID+".json")
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return a.showError(fmt.Errorf("failed to save profile: %w", err))
	}

	return nil
}

// DeleteProfile 删除一个配置文件
func (a *App) DeleteProfile(profileID string) error {
	filePath := filepath.Join(a.settings.ProfilesDir, profileID+".json")
	if err := os.Remove(filePath); err != nil {
		return a.showError(fmt.Errorf("failed to delete profile: %w", err))
	}
	return nil
}

// DuplicateProfile 复制一个配置文件
func (a *App) DuplicateProfile(p Profile) Profile {
	id := uuid.NewString()
	newProfile := Profile{
		ID:        id,
		Name:      p.Name + " Copy",
		Locations: p.Locations,
	}

	if err := a.SaveProfile(newProfile); err != nil {
		// Error already shown by SaveProfile
		return Profile{}
	}
	return newProfile
}

// GetProfilesDir 获取配置文件夹路径
func (a *App) GetProfilesDir() string {
	return a.settings.ProfilesDir
}

// OpenProfilesDir 打开配置文件夹
func (a *App) OpenProfilesDir() error {
	return openFolder(a.settings.ProfilesDir)
}

// watchProfilesDir 监控文件夹变化并通知前端
func (a *App) watchProfilesDir() error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return a.showError(fmt.Errorf("failed to create file watcher: %w", err))
	}
	defer watcher.Close()

	profilesDir := a.settings.ProfilesDir
	err = watcher.Add(profilesDir)
	if err != nil {
		return a.showError(fmt.Errorf("failed to watch profiles directory: %w", err))
	}

	log.Printf("Watching profiles directory: %s", profilesDir)

	for {
		select {
		case <-a.stopWatcher:
			log.Println("Stopping profiles watcher...")
			return nil
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			// 当文件被创建、删除、重命名或写入时，我们都通知前端进行刷新。
			if event.Op&fsnotify.Write == fsnotify.Write ||
				event.Op&fsnotify.Create == fsnotify.Create ||
				event.Op&fsnotify.Remove == fsnotify.Remove ||
				event.Op&fsnotify.Rename == fsnotify.Rename {
				runtime.EventsEmit(a.ctx, "profilesChanged")
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return nil
			}
			a.showError(fmt.Errorf("watcher error: %w", err))
		}
	}
}

// restartProfilesWatcher 重新启动配置文件夹监视器
func (a *App) restartProfilesWatcher() {
	// 停止旧的 watcher
	if a.stopWatcher != nil {
		close(a.stopWatcher)
	}

	// 启动新的监视器
	a.stopWatcher = make(chan struct{})
	go a.watchProfilesDir()

	// 通知前端配置可能已改变
	runtime.EventsEmit(a.ctx, "profilesChanged")
}

// openFolder 打开指定文件夹（跨平台）
func openFolder(folder string) error {
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", folder)
	case "darwin":
		cmd = exec.Command("open", folder)
	case "linux":
		cmd = exec.Command("xdg-open", folder)
	default:
		return fmt.Errorf("unsupported operating system: %s", goruntime.GOOS)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to open folder: %w", err)
	}
	return nil
}
