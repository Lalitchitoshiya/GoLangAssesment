package manager

import (
	"errors"
	"sort"
	"strings"
	"taskmanagement/storage"
	"taskmanagement/task"
	"time"
)

// Custom errors for validation
var (
	ErrEmptyTitle   = errors.New("task title cannot be empty")
	ErrTaskNotFound = errors.New("task not found")
	ErrDuplicateID  = errors.New("duplicate task ID")
	ErrInvalidID    = errors.New("invalid task ID")
	ErrSaveTimeout  = errors.New("save operation timed out")
)

// Manager handles task operations with storage abstraction
type Manager struct {
	tasks   map[int]*task.Task
	storage storage.Storage
	nextID  int
}

// NewManager creates a new Manager instance and loads existing tasks
func NewManager(s storage.Storage) (*Manager, error) {
	m := &Manager{
		tasks:   make(map[int]*task.Task),
		storage: s,
		nextID:  1,
	}

	// Load existing tasks from storage
	err := m.loadTasks()
	if err != nil {
		return nil, err
	}

	return m, nil
}

// loadTasks loads tasks from storage into the map
func (m *Manager) loadTasks() error {
	tasks, err := m.storage.Load()
	if err != nil {
		return err
	}

	for i := range tasks {
		t := tasks[i]
		m.tasks[t.ID] = &t
		if t.ID >= m.nextID {
			m.nextID = t.ID + 1
		}
	}

	return nil
}

// AddTask creates a new task with the given title
func (m *Manager) AddTask(title string) (*task.Task, error) {
	// Validate input
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, ErrEmptyTitle
	}

	// Create new task with unique ID
	newTask := task.NewTask(m.nextID, title)

	// Prevent duplicate IDs (defensive check)
	if _, exists := m.tasks[newTask.ID]; exists {
		return nil, ErrDuplicateID
	}

	m.tasks[newTask.ID] = newTask
	m.nextID++

	return newTask, nil
}

// CompleteTask marks a task as completed by ID
func (m *Manager) CompleteTask(id int) error {
	// Validate ID
	if id <= 0 {
		return ErrInvalidID
	}

	t, exists := m.tasks[id]
	if !exists {
		return ErrTaskNotFound
	}

	// Use pointer receiver method to mutate
	t.Complete()
	return nil
}

// GetTask retrieves a task by ID
func (m *Manager) GetTask(id int) (*task.Task, error) {
	// Validate ID
	if id <= 0 {
		return nil, ErrInvalidID
	}

	t, exists := m.tasks[id]
	if !exists {
		return nil, ErrTaskNotFound
	}

	return t, nil
}

// ListTasks returns all tasks sorted by ID
func (m *Manager) ListTasks() []*task.Task {
	tasks := make([]*task.Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		tasks = append(tasks, t)
	}

	// Sort by ID for consistent output
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID < tasks[j].ID
	})

	return tasks
}

// DeleteTask removes a task by ID
func (m *Manager) DeleteTask(id int) error {
	// Validate ID
	if id <= 0 {
		return ErrInvalidID
	}

	if _, exists := m.tasks[id]; !exists {
		return ErrTaskNotFound
	}

	delete(m.tasks, id)
	return nil
}

// Save persists all tasks to storage (synchronous)
func (m *Manager) Save() error {
	tasks := m.tasksToSlice()
	return m.storage.Save(tasks)
}

// SaveAsync saves tasks asynchronously using goroutines and channels
func (m *Manager) SaveAsync() <-chan error {
	resultChan := make(chan error, 1)

	// Create a copy of tasks for the goroutine
	tasks := m.tasksToSlice()

	go func() {
		err := m.storage.Save(tasks)
		resultChan <- err
		close(resultChan)
	}()

	return resultChan
}

// SaveWithTimeout saves tasks asynchronously with a timeout
func (m *Manager) SaveWithTimeout(timeout time.Duration) error {
	resultChan := m.SaveAsync()

	select {
	case err := <-resultChan:
		return err
	case <-time.After(timeout):
		return ErrSaveTimeout
	}
}

// tasksToSlice converts the internal map to a slice for storage
func (m *Manager) tasksToSlice() []task.Task {
	tasks := make([]task.Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		tasks = append(tasks, *t)
	}

	// Sort by ID for consistent output
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID < tasks[j].ID
	})

	return tasks
}

// TaskCount returns the number of tasks
func (m *Manager) TaskCount() int {
	return len(m.tasks)
}
