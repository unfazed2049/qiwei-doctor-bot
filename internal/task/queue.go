package task

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Task represents a processing task
type Task struct {
	ID        string
	FilePath  string
	FileType  string
	CreatedAt time.Time
	ProcessFn func() error
}

// Queue manages task processing in serial order
type Queue struct {
	tasks      chan *Task
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	processing sync.Mutex

	// Callbacks
	onStart    func(taskID string)
	onComplete func(taskID string, duration time.Duration)
	onError    func(taskID string, err error, duration time.Duration)
}

// Config contains queue configuration
type Config struct {
	BufferSize int
	OnStart    func(taskID string)
	OnComplete func(taskID string, duration time.Duration)
	OnError    func(taskID string, err error, duration time.Duration)
}

// NewQueue creates a new task queue
func NewQueue(cfg Config) *Queue {
	if cfg.BufferSize == 0 {
		cfg.BufferSize = 100 // Default buffer size
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Queue{
		tasks:      make(chan *Task, cfg.BufferSize),
		ctx:        ctx,
		cancel:     cancel,
		onStart:    cfg.OnStart,
		onComplete: cfg.OnComplete,
		onError:    cfg.OnError,
	}
}

// Start begins processing tasks from the queue
func (q *Queue) Start() {
	q.wg.Add(1)
	go q.processLoop()
	log.Println("Task queue started")
}

// Stop stops the queue and waits for current task to complete
func (q *Queue) Stop() {
	log.Println("Stopping task queue...")
	q.cancel()
	close(q.tasks)
	q.wg.Wait()
	log.Println("Task queue stopped")
}

// Enqueue adds a task to the queue
func (q *Queue) Enqueue(filePath, fileType string, processFn func() error) (string, error) {
	taskID := uuid.New().String()

	task := &Task{
		ID:        taskID,
		FilePath:  filePath,
		FileType:  fileType,
		CreatedAt: time.Now(),
		ProcessFn: processFn,
	}

	select {
	case q.tasks <- task:
		log.Printf("Task enqueued: %s (file: %s)", taskID, filePath)
		return taskID, nil
	case <-q.ctx.Done():
		return "", fmt.Errorf("queue is stopped")
	default:
		return "", fmt.Errorf("queue is full")
	}
}

// processLoop processes tasks serially
func (q *Queue) processLoop() {
	defer q.wg.Done()

	for {
		select {
		case <-q.ctx.Done():
			return

		case task, ok := <-q.tasks:
			if !ok {
				return
			}
			q.processTask(task)
		}
	}
}

// processTask processes a single task
func (q *Queue) processTask(task *Task) {
	// Lock to ensure serial processing
	q.processing.Lock()
	defer q.processing.Unlock()

	log.Printf("Processing task: %s (file: %s)", task.ID, task.FilePath)
	startTime := time.Now()

	// Call onStart callback
	if q.onStart != nil {
		q.onStart(task.ID)
	}

	// Execute task
	err := task.ProcessFn()
	duration := time.Since(startTime)

	if err != nil {
		log.Printf("Task failed: %s - %v (duration: %v)", task.ID, err, duration)
		if q.onError != nil {
			q.onError(task.ID, err, duration)
		}
	} else {
		log.Printf("Task completed: %s (duration: %v)", task.ID, duration)
		if q.onComplete != nil {
			q.onComplete(task.ID, duration)
		}
	}
}

// GetQueueSize returns the current number of pending tasks
func (q *Queue) GetQueueSize() int {
	return len(q.tasks)
}

// IsProcessing returns true if a task is currently being processed
func (q *Queue) IsProcessing() bool {
	// Try to acquire lock non-blocking
	acquired := q.processing.TryLock()
	if acquired {
		q.processing.Unlock()
		return false
	}
	return true
}
