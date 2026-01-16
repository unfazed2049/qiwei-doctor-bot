package config

import (
	"errors"
	"fmt"
	"os"
	"qiwei-doctor-bot/internal/database"
	"strconv"
	"strings"
)

// Settings represents all application configuration settings
type Settings struct {
	// File configuration
	WechatPath    string `json:"wechat_path"`
	BackupPath    string `json:"backup_path"`
	RetentionDays int    `json:"retention_days"`

	// Bailian AI configuration
	BailianBaseURL string `json:"bailian_base_url"`
	BailianAPIKey  string `json:"bailian_api_key"`

	// Feishu configuration
	FeishuAppID     string `json:"feishu_app_id"`
	FeishuAppSecret string `json:"feishu_app_secret"`
	FeishuAppToken  string `json:"feishu_app_token"`
	FeishuTableID   string `json:"feishu_table_id"`
}

// Config provides convenient access to application settings
type Config struct{}

// New creates a new Config instance
func New() *Config {
	return &Config{}
}

// Validate validates the settings
func (s *Settings) Validate() error {
	var errs []string

	// Validate file paths
	if s.WechatPath != "" {
		if _, err := os.Stat(s.WechatPath); os.IsNotExist(err) {
			errs = append(errs, "WeChat path does not exist")
		}
	}

	if s.BackupPath != "" {
		if _, err := os.Stat(s.BackupPath); os.IsNotExist(err) {
			errs = append(errs, "Backup path does not exist")
		}
	}

	// Validate retention days
	if s.RetentionDays < 1 || s.RetentionDays > 365 {
		errs = append(errs, "Retention days must be between 1 and 365")
	}

	// Validate Bailian configuration
	if s.BailianBaseURL != "" && !strings.HasPrefix(s.BailianBaseURL, "http") {
		errs = append(errs, "Bailian base URL must start with http or https")
	}

	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}

	return nil
}

// LoadSettings loads all settings from database
func (c *Config) LoadSettings() (*Settings, error) {
	settings := &Settings{
		RetentionDays:  30,                                                  // default
		BailianBaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1", // default
	}

	dbSettings, err := database.GetAllSettings()
	if err != nil {
		return nil, fmt.Errorf("failed to load settings: %w", err)
	}

	// Map database values to Settings struct
	if val, ok := dbSettings["wechat_path"]; ok {
		settings.WechatPath = val
	}
	if val, ok := dbSettings["backup_path"]; ok {
		settings.BackupPath = val
	}
	if val, ok := dbSettings["retention_days"]; ok {
		if days, err := strconv.Atoi(val); err == nil {
			settings.RetentionDays = days
		}
	}
	if val, ok := dbSettings["bailian_base_url"]; ok && val != "" {
		settings.BailianBaseURL = val
	}
	if val, ok := dbSettings["bailian_api_key"]; ok {
		settings.BailianAPIKey = val
	}
	if val, ok := dbSettings["feishu_app_id"]; ok {
		settings.FeishuAppID = val
	}
	if val, ok := dbSettings["feishu_app_secret"]; ok {
		settings.FeishuAppSecret = val
	}
	if val, ok := dbSettings["feishu_app_token"]; ok {
		settings.FeishuAppToken = val
	}
	if val, ok := dbSettings["feishu_table_id"]; ok {
		settings.FeishuTableID = val
	}

	return settings, nil
}

// SaveSettingsStruct saves a Settings struct to database
func (c *Config) SaveSettingsStruct(settings *Settings) error {
	// Validate settings first
	if err := settings.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Convert to map for database
	dbSettings := map[string]string{
		"wechat_path":       settings.WechatPath,
		"backup_path":       settings.BackupPath,
		"retention_days":    strconv.Itoa(settings.RetentionDays),
		"bailian_base_url":  settings.BailianBaseURL,
		"bailian_api_key":   settings.BailianAPIKey,
		"feishu_app_id":     settings.FeishuAppID,
		"feishu_app_secret": settings.FeishuAppSecret,
		"feishu_app_token":  settings.FeishuAppToken,
		"feishu_table_id":   settings.FeishuTableID,
	}

	return database.SetSettings(dbSettings)
}

// GetWechatPath returns the WeChat file storage path
func (c *Config) GetWechatPath() string {
	value, _ := database.GetSetting("wechat_path")
	return value
}

// SetWechatPath sets the WeChat file storage path
func (c *Config) SetWechatPath(path string) error {
	return database.SetSetting("wechat_path", path)
}

// GetBackupPath returns the backup path
func (c *Config) GetBackupPath() string {
	value, _ := database.GetSetting("backup_path")
	return value
}

// SetBackupPath sets the backup path
func (c *Config) SetBackupPath(path string) error {
	return database.SetSetting("backup_path", path)
}

// GetRetentionDays returns the retention days
func (c *Config) GetRetentionDays() int {
	value, _ := database.GetSetting("retention_days")
	days, _ := strconv.Atoi(value)
	if days == 0 {
		return 30 // default
	}
	return days
}

// SetRetentionDays sets the retention days
func (c *Config) SetRetentionDays(days int) error {
	return database.SetSetting("retention_days", strconv.Itoa(days))
}

// GetBailianBaseURL returns the Bailian base URL
func (c *Config) GetBailianBaseURL() string {
	value, _ := database.GetSetting("bailian_base_url")
	if value == "" {
		return "https://dashscope.aliyuncs.com/compatible-mode/v1"
	}
	return value
}

// SetBailianBaseURL sets the Bailian base URL
func (c *Config) SetBailianBaseURL(url string) error {
	return database.SetSetting("bailian_base_url", url)
}

// GetBailianAPIKey returns the Bailian API key
func (c *Config) GetBailianAPIKey() string {
	value, _ := database.GetSetting("bailian_api_key")
	return value
}

// SetBailianAPIKey sets the Bailian API key
func (c *Config) SetBailianAPIKey(key string) error {
	return database.SetSetting("bailian_api_key", key)
}

// GetFeishuAppID returns the Feishu app ID
func (c *Config) GetFeishuAppID() string {
	value, _ := database.GetSetting("feishu_app_id")
	return value
}

// SetFeishuAppID sets the Feishu app ID
func (c *Config) SetFeishuAppID(appID string) error {
	return database.SetSetting("feishu_app_id", appID)
}

// GetFeishuAppSecret returns the Feishu app secret
func (c *Config) GetFeishuAppSecret() string {
	value, _ := database.GetSetting("feishu_app_secret")
	return value
}

// SetFeishuAppSecret sets the Feishu app secret
func (c *Config) SetFeishuAppSecret(secret string) error {
	return database.SetSetting("feishu_app_secret", secret)
}

// GetFeishuAppToken returns the Feishu app token
func (c *Config) GetFeishuAppToken() string {
	value, _ := database.GetSetting("feishu_app_token")
	return value
}

// SetFeishuAppToken sets the Feishu app token
func (c *Config) SetFeishuAppToken(token string) error {
	return database.SetSetting("feishu_app_token", token)
}

// GetFeishuTableID returns the Feishu table ID
func (c *Config) GetFeishuTableID() string {
	value, _ := database.GetSetting("feishu_table_id")
	return value
}

// SetFeishuTableID sets the Feishu table ID
func (c *Config) SetFeishuTableID(tableID string) error {
	return database.SetSetting("feishu_table_id", tableID)
}

// GetAllSettings returns all settings as a map
func (c *Config) GetAllSettings() (map[string]string, error) {
	return database.GetAllSettings()
}

// SaveSettings saves multiple settings at once
func (c *Config) SaveSettings(settings map[string]string) error {
	return database.SetSettings(settings)
}
