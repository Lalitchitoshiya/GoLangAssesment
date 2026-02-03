package storage

import "taskmanagement/task"

// Storage defines the interface for task persistence
type Storage interface {
	// Load retrieves all tasks from storage
	Load() ([]task.Task, error)
	// Save persists all tasks to storage
	Save([]task.Task) error
}
