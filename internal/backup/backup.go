package backup

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"qiwei-doctor-bot/internal/config"
	"time"
)

// Service handles backup operations
type Service struct {
	config *config.Config
	ticker *time.Ticker
	done   chan bool
}

// NewService creates a new backup service
func NewService(cfg *config.Config) *Service {
	return &Service{
		config: cfg,
		done:   make(chan bool),
	}
}

// Start starts the scheduled backup service
// Runs backup daily at 2:00 AM
func (s *Service) Start() {
	// Calculate time until next 2:00 AM
	now := time.Now()
	next2AM := time.Date(now.Year(), now.Month(), now.Day(), 2, 0, 0, 0, now.Location())
	if now.After(next2AM) {
		next2AM = next2AM.Add(24 * time.Hour)
	}

	// Wait until 2:00 AM, then run backup every 24 hours
	time.AfterFunc(next2AM.Sub(now), func() {
		s.RunBackup()
		s.ticker = time.NewTicker(24 * time.Hour)
		go func() {
			for {
				select {
				case <-s.ticker.C:
					s.RunBackup()
				case <-s.done:
					return
				}
			}
		}()
	})
}

// Stop stops the scheduled backup service
func (s *Service) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
	s.done <- true
}

// RunBackup performs a backup of WeChat files and cleanup old backups
func (s *Service) RunBackup() error {
	wechatPath := s.config.GetWechatPath()
	backupPath := s.config.GetBackupPath()
	retentionDays := s.config.GetRetentionDays()

	if wechatPath == "" || backupPath == "" {
		return fmt.Errorf("wechat path or backup path not configured")
	}

	// Create backup directory if it doesn't exist
	if err := os.MkdirAll(backupPath, 0755); err != nil {
		return fmt.Errorf("failed to create backup directory: %w", err)
	}

	// Create timestamped backup folder
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	backupDir := filepath.Join(backupPath, fmt.Sprintf("backup_%s", timestamp))

	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return fmt.Errorf("failed to create backup folder: %w", err)
	}

	// Copy files from WeChat path to backup folder
	if err := copyDir(wechatPath, backupDir); err != nil {
		return fmt.Errorf("backup failed: %w", err)
	}

	// Cleanup old backups
	if err := s.cleanupOldBackups(backupPath, retentionDays); err != nil {
		return fmt.Errorf("cleanup old backups failed: %w", err)
	}

	return nil
}

// cleanupOldBackups removes backup folders older than retention days
func (s *Service) cleanupOldBackups(backupPath string, retentionDays int) error {
	entries, err := os.ReadDir(backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup directory: %w", err)
	}

	cutoffTime := time.Now().AddDate(0, 0, -retentionDays)

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Check if backup folder is older than retention period
		if info.ModTime().Before(cutoffTime) {
			backupDir := filepath.Join(backupPath, entry.Name())
			if err := os.RemoveAll(backupDir); err != nil {
				fmt.Printf("Warning: failed to remove old backup %s: %v\n", backupDir, err)
			}
		}
	}

	return nil
}

// copyDir recursively copies a directory
func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Calculate destination path
		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		dstPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			// Create directory
			return os.MkdirAll(dstPath, info.Mode())
		}

		// Copy file
		return copyFile(path, dstPath)
	})
}

// copyFile copies a single file
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// CleanupCache removes all files from the .cache directory
func CleanupCache() error {
	cacheDir := ".cache"

	// Check if cache directory exists
	if _, err := os.Stat(cacheDir); os.IsNotExist(err) {
		return nil // Nothing to clean
	}

	// Remove all contents
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return fmt.Errorf("failed to read cache directory: %w", err)
	}

	for _, entry := range entries {
		path := filepath.Join(cacheDir, entry.Name())
		if err := os.RemoveAll(path); err != nil {
			return fmt.Errorf("failed to remove %s: %w", path, err)
		}
	}

	return nil
}

// GetCacheSize returns the total size of cache directory in bytes
func GetCacheSize() (int64, error) {
	cacheDir := ".cache"
	var totalSize int64

	err := filepath.Walk(cacheDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			// If cache directory doesn't exist, return 0
			if os.IsNotExist(err) {
				return filepath.SkipDir
			}
			return err
		}
		if !info.IsDir() {
			totalSize += info.Size()
		}
		return nil
	})

	if err != nil && os.IsNotExist(err) {
		return 0, nil
	}

	return totalSize, err
}
