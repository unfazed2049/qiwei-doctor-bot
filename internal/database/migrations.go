package database

// runMigrations runs all database migrations
func runMigrations() error {
	// Create settings table
	if err := createSettingsTable(); err != nil {
		return err
	}

	// Create tasks table
	if err := createTasksTable(); err != nil {
		return err
	}

	// Insert default settings
	if err := insertDefaultSettings(); err != nil {
		return err
	}

	return nil
}

// createSettingsTable creates the settings table
func createSettingsTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err := DB.Exec(query)
	return err
}

// createTasksTable creates the tasks table
func createTasksTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS tasks (
		id TEXT PRIMARY KEY,
		file_name TEXT NOT NULL,
		file_path TEXT NOT NULL,
		file_type TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		error_message TEXT,
		extracted_data TEXT,
		feishu_record_id TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		started_at TIMESTAMP,
		completed_at TIMESTAMP,
		duration_ms INTEGER
	);

	CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
	CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at);
	`
	_, err := DB.Exec(query)
	return err
}

// insertDefaultSettings inserts default settings if they don't exist
func insertDefaultSettings() error {
	defaults := map[string]string{
		"bailian_base_url": "https://dashscope.aliyuncs.com/compatible-mode/v1",
		"retention_days":   "30",
	}

	for key, value := range defaults {
		// Check if key exists
		var exists bool
		err := DB.QueryRow("SELECT EXISTS(SELECT 1 FROM settings WHERE key = ?)", key).Scan(&exists)
		if err != nil {
			return err
		}

		// Insert if doesn't exist
		if !exists {
			_, err := DB.Exec("INSERT INTO settings (key, value) VALUES (?, ?)", key, value)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
