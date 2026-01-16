//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"log"
	"qiwei-doctor-bot/internal/config"
	"qiwei-doctor-bot/internal/database"
)

// Simple backend test to verify core functionality without GUI
func main() {
	fmt.Println("Testing WeChat File Processor Backend...")
	fmt.Println("==========================================")

	// Initialize database
	fmt.Println("\n1. Initializing database...")
	if err := database.Initialize(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()
	fmt.Println("✓ Database initialized successfully")

	// Test config
	fmt.Println("\n2. Testing configuration...")
	cfg := config.New()

	// Load settings
	settings, err := cfg.LoadSettings()
	if err != nil {
		log.Fatalf("Failed to load settings: %v", err)
	}
	fmt.Printf("✓ Settings loaded successfully\n")
	fmt.Printf("  - Bailian Base URL: %s\n", settings.BailianBaseURL)
	fmt.Printf("  - Retention Days: %d\n", settings.RetentionDays)

	// Test setting and getting values
	fmt.Println("\n3. Testing settings storage...")
	testPath := "/tmp/test-wechat-path"
	if err := cfg.SetWechatPath(testPath); err != nil {
		log.Fatalf("Failed to set wechat path: %v", err)
	}

	retrievedPath := cfg.GetWechatPath()
	if retrievedPath != testPath {
		log.Fatalf("Path mismatch: expected %s, got %s", testPath, retrievedPath)
	}
	fmt.Printf("✓ Settings storage working correctly\n")
	fmt.Printf("  - Test path: %s\n", retrievedPath)

	// Test task operations
	fmt.Println("\n4. Testing task operations...")
	tasks, err := database.GetAllTasks("")
	if err != nil {
		log.Fatalf("Failed to get tasks: %v", err)
	}
	fmt.Printf("✓ Task operations working correctly\n")
	fmt.Printf("  - Current tasks: %d\n", len(tasks))

	fmt.Println("\n==========================================")
	fmt.Println("All backend tests passed! ✓")
	fmt.Println("\nYou can now start the application with:")
	fmt.Println("  ./dev.sh")
	fmt.Println("\nOr access the web interface after running:")
	fmt.Println("  JSC_SIGNAL_FOR_GC=0 wails dev")
	fmt.Println("  Then navigate to: http://localhost:34115")
}
