package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	SettingsFileName = "settings.json"
	DefaultInterval  = 20 // 默认默认连点间隔 (ms)
)

// Settings 应用全局设置
type Settings struct {
	Theme           string `json:"theme"`
	ProfilesDir     string `json:"profilesDir"`
	DefaultInterval int    `json:"defaultInterval"` // 默认连点间隔 (ms)
}

// getDefaultSettings 获取默认设置
func (a *App) getDefaultSettings() Settings {
	appDataDir := a.getAppDataDir()
	return Settings{
		Theme:           "system",
		ProfilesDir:     filepath.Join(appDataDir, ProfilesDir),
		DefaultInterval: DefaultInterval,
	}
}

// loadSettings 从文件加载设置，如果文件不存在则创建默认设置
func (a *App) loadSettings() (Settings, error) {
	settingsPath := a.getSettingsPath()

	// 如果文件不存在，创建默认设置
	if _, err := os.Stat(settingsPath); os.IsNotExist(err) {
		defaultSettings := a.getDefaultSettings()
		if err := a.saveSettingsToFile(defaultSettings); err != nil {
			return Settings{}, fmt.Errorf("failed to create default settings: %w", err)
		}
		return defaultSettings, nil
	}

	// 读取现有设置
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		return Settings{}, fmt.Errorf("failed to read settings file: %w", err)
	}

	var settings Settings
	if err := json.Unmarshal(data, &settings); err != nil {
		return Settings{}, fmt.Errorf("failed to parse settings: %w", err)
	}

	return settings, nil
}

// saveSettingsToFile 保存设置到文件（内部方法）
func (a *App) saveSettingsToFile(s Settings) error {
	// 确保 AppData 目录存在
	appDataDir := a.getAppDataDir()
	if err := os.MkdirAll(appDataDir, 0755); err != nil {
		return fmt.Errorf("failed to create app data directory: %w", err)
	}

	// 确保 ProfilesDir 存在
	if err := os.MkdirAll(s.ProfilesDir, 0755); err != nil {
		return fmt.Errorf("failed to create profiles directory: %w", err)
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}

	settingsPath := a.getSettingsPath()
	if err := os.WriteFile(settingsPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write settings file: %w", err)
	}

	return nil
}

// GetSettings 获取当前设置
func (a *App) GetSettings() Settings {
	return a.settings
}

// UpdateSettings 更新设置
func (a *App) UpdateSettings(newSettings Settings) error {
	// 验证输入
	if newSettings.Theme != "system" && newSettings.Theme != "dark" && newSettings.Theme != "light" {
		return a.showError(fmt.Errorf("invalid theme: %s", newSettings.Theme))
	}
	if newSettings.ProfilesDir == "" {
		return a.showError(fmt.Errorf("profiles directory cannot be empty"))
	}
	if newSettings.DefaultInterval < 10 {
		return a.showError(fmt.Errorf("default interval must be at least 10ms"))
	}

	// 如果 ProfilesDir 改变了，需要额外处理
	oldProfilesDir := a.settings.ProfilesDir
	profilesDirChanged := oldProfilesDir != newSettings.ProfilesDir

	// 保存到文件
	if err := a.saveSettingsToFile(newSettings); err != nil {
		return a.showError(err)
	}

	// 更新内存中的设置
	a.settings = newSettings

	// 如果 ProfilesDir 改变，需要重新监视新目录
	if profilesDirChanged {
		a.restartProfilesWatcher()
	}

	// 通知前端设置已更新
	runtime.EventsEmit(a.ctx, "settingsChanged", newSettings)

	return nil
}

// ResetSettings 重置为默认设置
func (a *App) ResetSettings() error {
	defaultSettings := a.getDefaultSettings()
	return a.UpdateSettings(defaultSettings)
}

// getAppDataDir 获取 AppData 目录路径
func (a *App) getAppDataDir() string {
	// Windows: %APPDATA%/HikariPunch
	// macOS: ~/Library/Application Support/HikariPunch
	// Linux: ~/.config/HikariPunch
	homeDir, err := os.UserConfigDir() // 获取用户配置目录
	if err != nil {
		// Fallback: 使用当前工作目录
		ex, _ := os.Executable()
		return filepath.Dir(ex)
	}
	return filepath.Join(homeDir, "HikariPunch")
}

// getSettingsPath 获取 settings 文件完整路径
func (a *App) getSettingsPath() string {
	return filepath.Join(a.getAppDataDir(), SettingsFileName)
}
