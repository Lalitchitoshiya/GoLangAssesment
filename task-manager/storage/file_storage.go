package storage

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"taskmanagement/task"
)

// FileStorage implements Storage interface using JSON file persistence
type FileStorage struct {
	FileName string
}

// NewFileStorage creates a new FileStorage instance
func NewFileStorage(fileName string) *FileStorage {
	return &FileStorage{
		FileName: fileName,
	}
}

// Load retrieves all tasks from the JSON file
func (fs *FileStorage) Load() ([]task.Task, error) {
	file, err := os.Open(fs.FileName)
	if err != nil {
		// Handle missing file - return empty slice
		if os.IsNotExist(err) {
			return []task.Task{}, nil
		}
		return nil, err
	}
	defer file.Close()

	// Read file content
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	// Handle empty file - return empty slice
	if len(data) == 0 {
		return []task.Task{}, nil
	}

	// Decode JSON
	var tasks []task.Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		// Handle corrupted JSON
		return nil, errors.New("corrupted JSON data in file: " + err.Error())
	}

	return tasks, nil
}

// Save persists all tasks to the JSON file
func (fs *FileStorage) Save(tasks []task.Task) error {
	// Create or truncate the file
	file, err := os.Create(fs.FileName)
	if err != nil {
		return err
	}
	defer file.Close()

	// Encode tasks to JSON with indentation for readability
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(tasks)
	if err != nil {
		return err
	}

	return nil
}
