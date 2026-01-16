package main

import (
	"context"
	"fmt"
	"qiwei-doctor-bot/internal/backup"
	"qiwei-doctor-bot/internal/config"
	"qiwei-doctor-bot/internal/database"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx           context.Context
	config        *config.Config
	backupService *backup.Service
}

// NewApp creates a new App application struct
func NewApp() *App {
	cfg := config.New()
	return &App{
		config:        cfg,
		backupService: backup.NewService(cfg),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Initialize database
	if err := database.Initialize(); err != nil {
		runtime.LogErrorf(ctx, "Failed to initialize database: %v", err)
		return
	}

	// Start the scheduled backup service
	a.backupService.Start()
}

// shutdown is called when the app is closing
func (a *App) shutdown(ctx context.Context) {
	// Stop the backup service
	if a.backupService != nil {
		a.backupService.Stop()
	}

	// Close database connection
	if err := database.Close(); err != nil {
		runtime.LogErrorf(ctx, "Failed to close database: %v", err)
	}
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// GetSettings returns all application settings
func (a *App) GetSettings() (*config.Settings, error) {
	return a.config.LoadSettings()
}

// SaveSettings saves application settings
func (a *App) SaveSettings(settings *config.Settings) error {
	return a.config.SaveSettingsStruct(settings)
}

// GetWechatPath returns the WeChat file storage path
func (a *App) GetWechatPath() string {
	return a.config.GetWechatPath()
}

// SetWechatPath sets the WeChat file storage path
func (a *App) SetWechatPath(path string) error {
	return a.config.SetWechatPath(path)
}

// GetBackupPath returns the backup path
func (a *App) GetBackupPath() string {
	return a.config.GetBackupPath()
}

// SetBackupPath sets the backup path
func (a *App) SetBackupPath(path string) error {
	return a.config.SetBackupPath(path)
}

// GetRetentionDays returns the retention days
func (a *App) GetRetentionDays() int {
	return a.config.GetRetentionDays()
}

// SetRetentionDays sets the retention days
func (a *App) SetRetentionDays(days int) error {
	return a.config.SetRetentionDays(days)
}

// GetBailianBaseURL returns the Bailian base URL
func (a *App) GetBailianBaseURL() string {
	return a.config.GetBailianBaseURL()
}

// SetBailianBaseURL sets the Bailian base URL
func (a *App) SetBailianBaseURL(url string) error {
	return a.config.SetBailianBaseURL(url)
}

// GetBailianAPIKey returns the Bailian API key
func (a *App) GetBailianAPIKey() string {
	return a.config.GetBailianAPIKey()
}

// SetBailianAPIKey sets the Bailian API key
func (a *App) SetBailianAPIKey(key string) error {
	return a.config.SetBailianAPIKey(key)
}

// GetFeishuAppID returns the Feishu app ID
func (a *App) GetFeishuAppID() string {
	return a.config.GetFeishuAppID()
}

// SetFeishuAppID sets the Feishu app ID
func (a *App) SetFeishuAppID(appID string) error {
	return a.config.SetFeishuAppID(appID)
}

// GetFeishuAppSecret returns the Feishu app secret
func (a *App) GetFeishuAppSecret() string {
	return a.config.GetFeishuAppSecret()
}

// SetFeishuAppSecret sets the Feishu app secret
func (a *App) SetFeishuAppSecret(secret string) error {
	return a.config.SetFeishuAppSecret(secret)
}

// GetFeishuAppToken returns the Feishu app token
func (a *App) GetFeishuAppToken() string {
	return a.config.GetFeishuAppToken()
}

// SetFeishuAppToken sets the Feishu app token
func (a *App) SetFeishuAppToken(token string) error {
	return a.config.SetFeishuAppToken(token)
}

// GetFeishuTableID returns the Feishu table ID
func (a *App) GetFeishuTableID() string {
	return a.config.GetFeishuTableID()
}

// SetFeishuTableID sets the Feishu table ID
func (a *App) SetFeishuTableID(tableID string) error {
	return a.config.SetFeishuTableID(tableID)
}

// GetTasks retrieves all tasks with optional status filter
func (a *App) GetTasks(status string) ([]*database.TaskDTO, error) {
	tasks, err := database.GetAllTasks(status)
	if err != nil {
		return nil, err
	}

	// Convert to DTOs
	dtos := make([]*database.TaskDTO, len(tasks))
	for i, task := range tasks {
		dtos[i] = task.ToDTO()
	}

	return dtos, nil
}

// GetTask retrieves a task by ID
func (a *App) GetTask(id string) (*database.TaskDTO, error) {
	task, err := database.GetTask(id)
	if err != nil || task == nil {
		return nil, err
	}
	return task.ToDTO(), nil
}

// DeleteTask deletes a task by ID
func (a *App) DeleteTask(id string) error {
	return database.DeleteTask(id)
}

// emitTaskUpdate sends a task update event to the frontend (internal use only)
func (a *App) emitTaskUpdate(task *database.Task) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "task:update", task.ToDTO())
	}
}

// ProcessFileForPlayground processes a single file and returns extracted data without saving
func (a *App) ProcessFileForPlayground(filePath string) (map[string]interface{}, error) {
	// TODO: Implement playground file processing
	// This will be a simplified version that doesn't create database records
	// For now, return a placeholder response
	return map[string]interface{}{
		"status":  "success",
		"message": "Playground processing not yet implemented",
		"data": map[string]string{
			"姓名":   "测试医生",
			"工作单位": "测试医院",
			"科室":   "测试科",
		},
	}, nil
}

// RunBackupNow manually triggers a backup operation
func (a *App) RunBackupNow() error {
	backupService := backup.NewService(a.config)
	return backupService.RunBackup()
}

// CleanupCache cleans the .cache directory and returns the freed space
func (a *App) CleanupCache() (string, error) {
	// Get size before cleanup
	sizeBefore, err := backup.GetCacheSize()
	if err != nil {
		return "", fmt.Errorf("failed to get cache size: %w", err)
	}

	// Perform cleanup
	if err := backup.CleanupCache(); err != nil {
		return "", fmt.Errorf("cleanup failed: %w", err)
	}

	// Format size in human-readable format
	sizeFormatted := formatBytes(sizeBefore)
	return sizeFormatted, nil
}

// GetCacheSize returns the current cache size in human-readable format
func (a *App) GetCacheSize() (string, error) {
	size, err := backup.GetCacheSize()
	if err != nil {
		return "", err
	}
	return formatBytes(size), nil
}

// formatBytes converts bytes to human-readable format
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
