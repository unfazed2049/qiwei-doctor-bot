//go:build ignore
// +build ignore

// Development HTTP API Server
// This server provides HTTP endpoints for frontend development when Wails GUI is not available
// Run with: go run dev_api_server.go

package main

import (
	"log"
	"net/http"
	"qiwei-doctor-bot/internal/backup"
	"qiwei-doctor-bot/internal/config"
	"qiwei-doctor-bot/internal/database"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	log.Println("🚀 Starting Development API Server...")

	// Initialize database
	log.Println("📦 Initializing database...")
	if err := database.Initialize(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()
	log.Println("✓ Database initialized")

	// Create app instance
	cfg := config.New()
	backupService := backup.NewService(cfg)
	defer backupService.Stop()

	// Create Echo instance
	e := echo.New()
	e.HideBanner = true

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// API Routes
	api := e.Group("/api")

	// Settings endpoints
	api.GET("/settings", func(c echo.Context) error {
		settings, err := cfg.LoadSettings()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, settings)
	})

	api.POST("/settings", func(c echo.Context) error {
		var settings config.Settings
		if err := c.Bind(&settings); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		if err := cfg.SaveSettingsStruct(&settings); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]string{"message": "Settings saved"})
	})

	// Tasks endpoints
	api.GET("/tasks", func(c echo.Context) error {
		status := c.QueryParam("status")
		tasks, err := database.GetAllTasks(status)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		// Convert to DTOs
		dtos := make([]*database.TaskDTO, len(tasks))
		for i, task := range tasks {
			dtos[i] = task.ToDTO()
		}

		return c.JSON(http.StatusOK, dtos)
	})

	api.GET("/tasks/:id", func(c echo.Context) error {
		id := c.Param("id")
		task, err := database.GetTask(id)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		if task == nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Task not found"})
		}
		return c.JSON(http.StatusOK, task.ToDTO())
	})

	api.DELETE("/tasks/:id", func(c echo.Context) error {
		id := c.Param("id")
		if err := database.DeleteTask(id); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]string{"message": "Task deleted"})
	})

	// Backup endpoints
	api.POST("/backup/run", func(c echo.Context) error {
		if err := backupService.RunBackup(); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]string{"message": "Backup completed"})
	})

	api.GET("/cache/size", func(c echo.Context) error {
		size, err := backup.GetCacheSize()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]int64{"size": size})
	})

	api.POST("/cache/cleanup", func(c echo.Context) error {
		sizeBefore, err := backup.GetCacheSize()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		if err := backup.CleanupCache(); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		return c.JSON(http.StatusOK, map[string]interface{}{
			"message": "Cache cleaned",
			"freed":   sizeBefore,
		})
	})

	// Playground endpoint
	api.POST("/playground/process", func(c echo.Context) error {
		var req struct {
			FilePath string `json:"filePath"`
		}
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		// TODO: Implement playground processing
		return c.JSON(http.StatusOK, map[string]interface{}{
			"status":  "success",
			"message": "Playground processing not yet implemented",
			"data": map[string]string{
				"姓名":   "测试医生",
				"工作单位": "测试医院",
				"科室":   "测试科",
			},
		})
	})

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status": "ok",
			"server": "dev-api",
		})
	})

	// Start server
	port := ":8080"
	log.Println("✓ Development API Server ready")
	log.Printf("📡 Listening on http://localhost%s\n", port)
	log.Println("📋 Available endpoints:")
	log.Println("   GET  /health")
	log.Println("   GET  /api/settings")
	log.Println("   POST /api/settings")
	log.Println("   GET  /api/tasks")
	log.Println("   GET  /api/tasks/:id")
	log.Println("   DELETE /api/tasks/:id")
	log.Println("   POST /api/backup/run")
	log.Println("   GET  /api/cache/size")
	log.Println("   POST /api/cache/cleanup")
	log.Println("   POST /api/playground/process")
	log.Println("")
	log.Println("💡 Frontend should use: http://localhost:8080/api/*")
	log.Println("🔧 Press Ctrl+C to stop")

	if err := e.Start(port); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v", err)
	}
}
