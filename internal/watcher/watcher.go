package watcher

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// FileEvent represents a file system event
type FileEvent struct {
	Path      string
	Operation string // create, write, remove
	Timestamp time.Time
}

// EventHandler is a function that handles file events
type EventHandler func(event FileEvent) error

// Watcher monitors file system changes with debouncing
type Watcher struct {
	watcher       *fsnotify.Watcher
	watchPath     string
	debounceDelay time.Duration
	handler       EventHandler
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup

	// Debouncing mechanism
	pendingEvents map[string]*time.Timer
	eventsMutex   sync.Mutex
}

// Config contains watcher configuration
type Config struct {
	WatchPath     string
	DebounceDelay time.Duration
	Handler       EventHandler
}

// New creates a new file watcher
func New(cfg Config) (*Watcher, error) {
	if cfg.WatchPath == "" {
		return nil, fmt.Errorf("watch path cannot be empty")
	}

	if cfg.Handler == nil {
		return nil, fmt.Errorf("event handler cannot be nil")
	}

	if cfg.DebounceDelay == 0 {
		cfg.DebounceDelay = 500 * time.Millisecond // default 500ms
	}

	// Check if watch path exists
	if _, err := os.Stat(cfg.WatchPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("watch path does not exist: %s", cfg.WatchPath)
	}

	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create fsnotify watcher: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	w := &Watcher{
		watcher:       fsWatcher,
		watchPath:     cfg.WatchPath,
		debounceDelay: cfg.DebounceDelay,
		handler:       cfg.Handler,
		ctx:           ctx,
		cancel:        cancel,
		pendingEvents: make(map[string]*time.Timer),
	}

	return w, nil
}

// Start begins monitoring the file system
func (w *Watcher) Start() error {
	// Add watch path
	if err := w.watcher.Add(w.watchPath); err != nil {
		return fmt.Errorf("failed to add watch path: %w", err)
	}

	log.Printf("Started watching directory: %s (debounce: %v)", w.watchPath, w.debounceDelay)

	// Start event processing goroutine
	w.wg.Add(1)
	go w.processEvents()

	return nil
}

// Stop stops the watcher
func (w *Watcher) Stop() error {
	log.Println("Stopping file watcher...")

	// Cancel context
	w.cancel()

	// Clear pending timers
	w.eventsMutex.Lock()
	for path, timer := range w.pendingEvents {
		timer.Stop()
		delete(w.pendingEvents, path)
	}
	w.eventsMutex.Unlock()

	// Close watcher
	if err := w.watcher.Close(); err != nil {
		return fmt.Errorf("failed to close watcher: %w", err)
	}

	// Wait for goroutines to finish
	w.wg.Wait()

	log.Println("File watcher stopped")
	return nil
}

// processEvents handles file system events
func (w *Watcher) processEvents() {
	defer w.wg.Done()

	for {
		select {
		case <-w.ctx.Done():
			return

		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			w.handleEvent(event)

		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("Watcher error: %v", err)
		}
	}
}

// handleEvent processes a single file system event with debouncing
func (w *Watcher) handleEvent(event fsnotify.Event) {
	// Skip if not a file we're interested in
	if !w.shouldProcessFile(event.Name) {
		return
	}

	// Skip marker files
	if w.isMarkerFile(event.Name) {
		return
	}

	// Only process Create and Write events
	if event.Op&fsnotify.Create != fsnotify.Create &&
		event.Op&fsnotify.Write != fsnotify.Write {
		return
	}

	// Debounce the event
	w.debounceEvent(event)
}

// shouldProcessFile checks if the file should be processed
func (w *Watcher) shouldProcessFile(path string) bool {
	// Get file extension
	ext := strings.ToLower(filepath.Ext(path))

	// Supported file types
	supportedExts := map[string]bool{
		".pdf":  true,
		".zip":  true,
		".rar":  true,
		".ppt":  true,
		".pptx": true,
		".doc":  true,
		".docx": true,
	}

	return supportedExts[ext]
}

// isMarkerFile checks if the file is a marker file (.processing or .done)
func (w *Watcher) isMarkerFile(path string) bool {
	name := filepath.Base(path)
	return strings.HasPrefix(name, ".") &&
		(strings.HasSuffix(name, ".processing") || strings.HasSuffix(name, ".done"))
}

// debounceEvent implements debouncing for file events
func (w *Watcher) debounceEvent(event fsnotify.Event) {
	w.eventsMutex.Lock()
	defer w.eventsMutex.Unlock()

	// Cancel existing timer for this file
	if timer, exists := w.pendingEvents[event.Name]; exists {
		timer.Stop()
	}

	// Create new timer
	timer := time.AfterFunc(w.debounceDelay, func() {
		w.eventsMutex.Lock()
		delete(w.pendingEvents, event.Name)
		w.eventsMutex.Unlock()

		// Process the event
		w.processFileEvent(event)
	})

	w.pendingEvents[event.Name] = timer
}

// processFileEvent handles the debounced file event
func (w *Watcher) processFileEvent(event fsnotify.Event) {
	// Verify file still exists
	if _, err := os.Stat(event.Name); os.IsNotExist(err) {
		log.Printf("File no longer exists, skipping: %s", event.Name)
		return
	}

	// Check for .processing or .done markers
	if w.hasMarkerFile(event.Name) {
		log.Printf("File already processed or processing, skipping: %s", event.Name)
		return
	}

	operation := "create"
	if event.Op&fsnotify.Write == fsnotify.Write {
		operation = "write"
	}

	fileEvent := FileEvent{
		Path:      event.Name,
		Operation: operation,
		Timestamp: time.Now(),
	}

	log.Printf("Processing file event: %s (%s)", event.Name, operation)

	// Call handler
	if err := w.handler(fileEvent); err != nil {
		log.Printf("Handler error for %s: %v", event.Name, err)
	}
}

// hasMarkerFile checks if .processing or .done marker exists for the file
func (w *Watcher) hasMarkerFile(filePath string) bool {
	dir := filepath.Dir(filePath)
	baseName := filepath.Base(filePath)

	processingMarker := filepath.Join(dir, "."+baseName+".processing")
	doneMarker := filepath.Join(dir, "."+baseName+".done")

	if _, err := os.Stat(processingMarker); err == nil {
		return true
	}

	if _, err := os.Stat(doneMarker); err == nil {
		return true
	}

	return false
}

// CreateMarkerFile creates a marker file (.processing or .done)
func CreateMarkerFile(filePath, markerType string) error {
	dir := filepath.Dir(filePath)
	baseName := filepath.Base(filePath)

	markerPath := filepath.Join(dir, "."+baseName+"."+markerType)

	file, err := os.Create(markerPath)
	if err != nil {
		return fmt.Errorf("failed to create marker file: %w", err)
	}
	defer file.Close()

	// Write timestamp
	_, err = file.WriteString(time.Now().Format(time.RFC3339))
	return err
}

// RemoveMarkerFile removes a marker file
func RemoveMarkerFile(filePath, markerType string) error {
	dir := filepath.Dir(filePath)
	baseName := filepath.Base(filePath)

	markerPath := filepath.Join(dir, "."+baseName+"."+markerType)

	if err := os.Remove(markerPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove marker file: %w", err)
	}

	return nil
}
