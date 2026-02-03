package task

import (
	"fmt"
	"time"
)

// Task represents a task in the task management system
type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

// Complete marks the task as completed
func (t *Task) Complete() {
	t.Completed = true
}

// String returns a formatted string representation of the task
func (t Task) String() string {
	status := "Pending"
	if t.Completed {
		status = "Completed"
	}
	return fmt.Sprintf("[%d] %s - %s (Created: %s)",
		t.ID,
		t.Title,
		status,
		t.CreatedAt.Format("2006-01-02 15:04:05"))
}

// NewTask creates a new task with the given ID and title
func NewTask(id int, title string) *Task {
	return &Task{
		ID:        id,
		Title:     title,
		Completed: false,
		CreatedAt: time.Now(),
	}
}
