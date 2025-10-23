package storage

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/diat01/task-tracker/internal/task"
)

const defaultFilePath = "tasks.json"

// Storage handles task persistence
type Storage struct {
	filePath string
}

// TaskStore represents the JSON structure for storing tasks
type TaskStore struct {
	Tasks      []*task.Task `json:"tasks"`
	NextID     int          `json:"nextId"`
}

// NewStorage creates a new storage instance
func NewStorage(filePath string) *Storage {
	if filePath == "" {
		filePath = defaultFilePath
	}
	return &Storage{filePath: filePath}
}

// Load reads tasks from the JSON file
func (s *Storage) Load() (*TaskStore, error) {
	// Check if file exists
	if _, err := os.Stat(s.filePath); os.IsNotExist(err) {
		// Create new file with empty task store
		store := &TaskStore{
			Tasks:  []*task.Task{},
			NextID: 1,
		}
		if err := s.Save(store); err != nil {
			return nil, err
		}
		return store, nil
	}

	// Read file
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return nil, err
	}

	// Parse JSON
	var store TaskStore
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, err
	}

	if store.Tasks == nil {
		store.Tasks = []*task.Task{}
	}
	if store.NextID == 0 {
		store.NextID = 1
	}

	return &store, nil
}

// Save writes tasks to the JSON file
func (s *Storage) Save(store *TaskStore) error {
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filePath, data, 0644)
}

// AddTask adds a new task to the store
func (s *Storage) AddTask(description string) (*task.Task, error) {
	store, err := s.Load()
	if err != nil {
		return nil, err
	}

	newTask, err := task.NewTask(store.NextID, description)
	if err != nil {
		return nil, err
	}

	store.Tasks = append(store.Tasks, newTask)
	store.NextID++

	if err := s.Save(store); err != nil {
		return nil, err
	}

	return newTask, nil
}

// UpdateTask updates a task's description
func (s *Storage) UpdateTask(id int, description string) (*task.Task, error) {
	store, err := s.Load()
	if err != nil {
		return nil, err
	}

	for _, t := range store.Tasks {
		if t.ID == id {
			if err := t.UpdateDescription(description); err != nil {
				return nil, err
			}
			if err := s.Save(store); err != nil {
				return nil, err
			}
			return t, nil
		}
	}

	return nil, errors.New("task not found")
}

// DeleteTask removes a task from the store
func (s *Storage) DeleteTask(id int) error {
	store, err := s.Load()
	if err != nil {
		return err
	}

	for i, t := range store.Tasks {
		if t.ID == id {
			store.Tasks = append(store.Tasks[:i], store.Tasks[i+1:]...)
			return s.Save(store)
		}
	}

	return errors.New("task not found")
}

// MarkTaskInProgress marks a task as in-progress
func (s *Storage) MarkTaskInProgress(id int) (*task.Task, error) {
	store, err := s.Load()
	if err != nil {
		return nil, err
	}

	for _, t := range store.Tasks {
		if t.ID == id {
			t.MarkInProgress()
			if err := s.Save(store); err != nil {
				return nil, err
			}
			return t, nil
		}
	}

	return nil, errors.New("task not found")
}

// MarkTaskDone marks a task as done
func (s *Storage) MarkTaskDone(id int) (*task.Task, error) {
	store, err := s.Load()
	if err != nil {
		return nil, err
	}

	for _, t := range store.Tasks {
		if t.ID == id {
			t.MarkDone()
			if err := s.Save(store); err != nil {
				return nil, err
			}
			return t, nil
		}
	}

	return nil, errors.New("task not found")
}

// ListTasks returns all tasks or filtered by status
func (s *Storage) ListTasks(statusFilter string) ([]*task.Task, error) {
	store, err := s.Load()
	if err != nil {
		return nil, err
	}

	if statusFilter == "" {
		return store.Tasks, nil
	}

	if !task.IsValidStatus(statusFilter) {
		return nil, errors.New("invalid status filter")
	}

	var filtered []*task.Task
	for _, t := range store.Tasks {
		if string(t.Status) == statusFilter {
			filtered = append(filtered, t)
		}
	}

	return filtered, nil
}
