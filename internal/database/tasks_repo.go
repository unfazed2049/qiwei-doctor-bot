package database

import (
	"database/sql"
	"time"
)

// Task represents a file processing task (internal use with time.Time)
// This type is for internal package use only
type Task struct {
	ID             string     `json:"id"`
	FileName       string     `json:"file_name"`
	FilePath       string     `json:"file_path"`
	FileType       string     `json:"file_type"`
	Status         string     `json:"status"`
	ErrorMessage   string     `json:"error_message,omitempty"`
	ExtractedData  string     `json:"extracted_data,omitempty"`
	FeishuRecordID string     `json:"feishu_record_id,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	DurationMs     int64      `json:"duration_ms,omitempty"`
}

// TaskDTO represents a task for frontend communication (with string timestamps)
type TaskDTO struct {
	ID             string `json:"id"`
	FileName       string `json:"file_name"`
	FilePath       string `json:"file_path"`
	FileType       string `json:"file_type"`
	Status         string `json:"status"`
	ErrorMessage   string `json:"error_message,omitempty"`
	ExtractedData  string `json:"extracted_data,omitempty"`
	FeishuRecordID string `json:"feishu_record_id,omitempty"`
	CreatedAt      string `json:"created_at"`
	StartedAt      string `json:"started_at,omitempty"`
	CompletedAt    string `json:"completed_at,omitempty"`
	DurationMs     int64  `json:"duration_ms,omitempty"`
}

// ToDTO converts a Task to TaskDTO for frontend
func (t *Task) ToDTO() *TaskDTO {
	dto := &TaskDTO{
		ID:             t.ID,
		FileName:       t.FileName,
		FilePath:       t.FilePath,
		FileType:       t.FileType,
		Status:         t.Status,
		ErrorMessage:   t.ErrorMessage,
		ExtractedData:  t.ExtractedData,
		FeishuRecordID: t.FeishuRecordID,
		CreatedAt:      t.CreatedAt.Format(time.RFC3339),
		DurationMs:     t.DurationMs,
	}

	if t.StartedAt != nil {
		dto.StartedAt = t.StartedAt.Format(time.RFC3339)
	}

	if t.CompletedAt != nil {
		dto.CompletedAt = t.CompletedAt.Format(time.RFC3339)
	}

	return dto
}

// CreateTask inserts a new task
func CreateTask(task *Task) error {
	query := `
	INSERT INTO tasks (id, file_name, file_path, file_type, status, created_at)
	VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`
	_, err := DB.Exec(query, task.ID, task.FileName, task.FilePath, task.FileType, task.Status)
	return err
}

// GetTask retrieves a task by ID
func GetTask(id string) (*Task, error) {
	task := &Task{}
	query := `
	SELECT id, file_name, file_path, file_type, status, 
	       COALESCE(error_message, ''), COALESCE(extracted_data, ''), 
	       COALESCE(feishu_record_id, ''), created_at, started_at, 
	       completed_at, COALESCE(duration_ms, 0)
	FROM tasks WHERE id = ?
	`
	err := DB.QueryRow(query, id).Scan(
		&task.ID, &task.FileName, &task.FilePath, &task.FileType, &task.Status,
		&task.ErrorMessage, &task.ExtractedData, &task.FeishuRecordID,
		&task.CreatedAt, &task.StartedAt, &task.CompletedAt, &task.DurationMs,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return task, err
}

// GetAllTasks retrieves all tasks with optional status filter
func GetAllTasks(status string) ([]*Task, error) {
	var query string
	var rows *sql.Rows
	var err error

	if status != "" {
		query = `
		SELECT id, file_name, file_path, file_type, status, 
		       COALESCE(error_message, ''), COALESCE(extracted_data, ''), 
		       COALESCE(feishu_record_id, ''), created_at, started_at, 
		       completed_at, COALESCE(duration_ms, 0)
		FROM tasks WHERE status = ? ORDER BY created_at DESC
		`
		rows, err = DB.Query(query, status)
	} else {
		query = `
		SELECT id, file_name, file_path, file_type, status, 
		       COALESCE(error_message, ''), COALESCE(extracted_data, ''), 
		       COALESCE(feishu_record_id, ''), created_at, started_at, 
		       completed_at, COALESCE(duration_ms, 0)
		FROM tasks ORDER BY created_at DESC
		`
		rows, err = DB.Query(query)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []*Task{}
	for rows.Next() {
		task := &Task{}
		err := rows.Scan(
			&task.ID, &task.FileName, &task.FilePath, &task.FileType, &task.Status,
			&task.ErrorMessage, &task.ExtractedData, &task.FeishuRecordID,
			&task.CreatedAt, &task.StartedAt, &task.CompletedAt, &task.DurationMs,
		)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	return tasks, rows.Err()
}

// UpdateTaskStatus updates the status of a task
func UpdateTaskStatus(id, status string) error {
	query := `UPDATE tasks SET status = ? WHERE id = ?`
	_, err := DB.Exec(query, status, id)
	return err
}

// UpdateTaskStarted marks a task as started
func UpdateTaskStarted(id string) error {
	query := `UPDATE tasks SET status = 'processing', started_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := DB.Exec(query, id)
	return err
}

// UpdateTaskCompleted marks a task as completed
func UpdateTaskCompleted(id string, extractedData string, feishuRecordID string, durationMs int64) error {
	query := `
	UPDATE tasks SET 
		status = 'completed',
		extracted_data = ?,
		feishu_record_id = ?,
		completed_at = CURRENT_TIMESTAMP,
		duration_ms = ?
	WHERE id = ?
	`
	_, err := DB.Exec(query, extractedData, feishuRecordID, durationMs, id)
	return err
}

// UpdateTaskFailed marks a task as failed
func UpdateTaskFailed(id string, errorMessage string, durationMs int64) error {
	query := `
	UPDATE tasks SET 
		status = 'failed',
		error_message = ?,
		completed_at = CURRENT_TIMESTAMP,
		duration_ms = ?
	WHERE id = ?
	`
	_, err := DB.Exec(query, errorMessage, durationMs, id)
	return err
}

// DeleteTask deletes a task
func DeleteTask(id string) error {
	_, err := DB.Exec("DELETE FROM tasks WHERE id = ?", id)
	return err
}
