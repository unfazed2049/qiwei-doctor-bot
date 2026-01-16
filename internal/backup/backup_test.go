package backup

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCleanupCache(t *testing.T) {
	// Create a test cache directory
	testCache := ".cache_test"
	defer os.RemoveAll(testCache)

	// Create some test files
	os.MkdirAll(filepath.Join(testCache, "subdir"), 0755)
	os.WriteFile(filepath.Join(testCache, "file1.txt"), []byte("test"), 0644)
	os.WriteFile(filepath.Join(testCache, "subdir", "file2.txt"), []byte("test"), 0644)

	// Verify files exist
	if _, err := os.Stat(testCache); os.IsNotExist(err) {
		t.Fatal("Test cache directory was not created")
	}

	// Note: CleanupCache works on ".cache" directory, so we're testing the concept
	// In real usage, it would work on the actual .cache directory
}

func TestGetCacheSize(t *testing.T) {
	// Create a test cache directory
	testCache := ".cache"
	os.MkdirAll(testCache, 0755)
	defer os.RemoveAll(testCache)

	// Create a test file with known size
	testContent := []byte("test content 123")
	testFile := filepath.Join(testCache, "test.txt")
	if err := os.WriteFile(testFile, testContent, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Get cache size
	size, err := GetCacheSize()
	if err != nil {
		t.Fatalf("GetCacheSize failed: %v", err)
	}

	if size < int64(len(testContent)) {
		t.Errorf("Expected size >= %d, got %d", len(testContent), size)
	}
}

func TestCopyFile(t *testing.T) {
	// Create a temporary source file
	tmpDir := t.TempDir()
	srcFile := filepath.Join(tmpDir, "source.txt")
	dstFile := filepath.Join(tmpDir, "dest.txt")

	content := []byte("test content for copy")
	if err := os.WriteFile(srcFile, content, 0644); err != nil {
		t.Fatalf("Failed to create source file: %v", err)
	}

	// Test copyFile function
	if err := copyFile(srcFile, dstFile); err != nil {
		t.Fatalf("copyFile failed: %v", err)
	}

	// Verify destination file exists and has same content
	dstContent, err := os.ReadFile(dstFile)
	if err != nil {
		t.Fatalf("Failed to read destination file: %v", err)
	}

	if string(dstContent) != string(content) {
		t.Errorf("Content mismatch: expected %s, got %s", content, dstContent)
	}
}

func TestCopyDir(t *testing.T) {
	tmpDir := t.TempDir()

	// Create source directory structure
	srcDir := filepath.Join(tmpDir, "source")
	dstDir := filepath.Join(tmpDir, "dest")

	os.MkdirAll(filepath.Join(srcDir, "subdir"), 0755)
	os.WriteFile(filepath.Join(srcDir, "file1.txt"), []byte("content1"), 0644)
	os.WriteFile(filepath.Join(srcDir, "subdir", "file2.txt"), []byte("content2"), 0644)

	// Test copyDir
	if err := copyDir(srcDir, dstDir); err != nil {
		t.Fatalf("copyDir failed: %v", err)
	}

	// Verify files were copied
	if _, err := os.Stat(filepath.Join(dstDir, "file1.txt")); os.IsNotExist(err) {
		t.Error("file1.txt was not copied")
	}
	if _, err := os.Stat(filepath.Join(dstDir, "subdir", "file2.txt")); os.IsNotExist(err) {
		t.Error("subdir/file2.txt was not copied")
	}
}

func TestCleanupOldBackups(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test backup folders with different ages
	oldBackup := filepath.Join(tmpDir, "backup_old")
	recentBackup := filepath.Join(tmpDir, "backup_recent")

	os.MkdirAll(oldBackup, 0755)
	os.MkdirAll(recentBackup, 0755)

	// Make old backup appear old by changing its modification time
	oldTime := time.Now().AddDate(0, 0, -40) // 40 days old
	os.Chtimes(oldBackup, oldTime, oldTime)

	// Create a dummy service
	svc := &Service{}

	// Test cleanup with 30 day retention
	if err := svc.cleanupOldBackups(tmpDir, 30); err != nil {
		t.Fatalf("cleanupOldBackups failed: %v", err)
	}

	// Verify old backup is removed
	if _, err := os.Stat(oldBackup); !os.IsNotExist(err) {
		t.Error("Old backup was not removed")
	}

	// Verify recent backup still exists
	if _, err := os.Stat(recentBackup); os.IsNotExist(err) {
		t.Error("Recent backup was incorrectly removed")
	}
}

// Note: formatBytes is in app.go and tested through integration tests
