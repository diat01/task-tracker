package task

import (
	"errors"
	"time"
)

// Status represents the state of a task
type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in-progress"
	StatusDone       Status = "done"
)

// Task represents a single task with its properties
type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// NewTask creates a new task with the given description
func NewTask(id int, description string) (*Task, error) {
	if description == "" {
		return nil, errors.New("task description cannot be empty")
	}

	now := time.Now()
	return &Task{
		ID:          id,
		Description: description,
		Status:      StatusTodo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// UpdateDescription updates the task's description
func (t *Task) UpdateDescription(description string) error {
	if description == "" {
		return errors.New("task description cannot be empty")
	}
	t.Description = description
	t.UpdatedAt = time.Now()
	return nil
}

// MarkInProgress changes the task status to in-progress
func (t *Task) MarkInProgress() {
	t.Status = StatusInProgress
	t.UpdatedAt = time.Now()
}

// MarkDone changes the task status to done
func (t *Task) MarkDone() {
	t.Status = StatusDone
	t.UpdatedAt = time.Now()
}

// IsValidStatus checks if a status string is valid
func IsValidStatus(status string) bool {
	return status == string(StatusTodo) ||
		   status == string(StatusInProgress) ||
		   status == string(StatusDone)
}
