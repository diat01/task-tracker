package storage

import (
	"os"
	"testing"

	"github.com/diat01/task-tracker/internal/task"
)

func setupTestStorage(t *testing.T) (*Storage, func()) {
	tmpFile := "test_tasks.json"
	storage := NewStorage(tmpFile)

	cleanup := func() {
		os.Remove(tmpFile)
	}

	return storage, cleanup
}

func TestStorage_AddTask(t *testing.T) {
	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	tests := []struct {
		name        string
		description string
		wantErr     bool
	}{
		{
			name:        "valid task",
			description: "Test task",
			wantErr:     false,
		},
		{
			name:        "empty description",
			description: "",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := storage.AddTask(tt.description)
			if (err != nil) != tt.wantErr {
				t.Errorf("AddTask() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && task == nil {
				t.Errorf("AddTask() returned nil task")
			}
		})
	}
}

func TestStorage_UpdateTask(t *testing.T) {
	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	// Add a task first
	addedTask, _ := storage.AddTask("Original description")

	tests := []struct {
		name        string
		id          int
		description string
		wantErr     bool
	}{
		{
			name:        "valid update",
			id:          addedTask.ID,
			description: "Updated description",
			wantErr:     false,
		},
		{
			name:        "non-existent task",
			id:          999,
			description: "Updated description",
			wantErr:     true,
		},
		{
			name:        "empty description",
			id:          addedTask.ID,
			description: "",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updatedTask, err := storage.UpdateTask(tt.id, tt.description)
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateTask() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && updatedTask.Description != tt.description {
				t.Errorf("UpdateTask() Description = %v, want %v", updatedTask.Description, tt.description)
			}
		})
	}
}

func TestStorage_DeleteTask(t *testing.T) {
	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	// Add a task first
	addedTask, _ := storage.AddTask("Task to delete")

	tests := []struct {
		name    string
		id      int
		wantErr bool
	}{
		{
			name:    "valid deletion",
			id:      addedTask.ID,
			wantErr: false,
		},
		{
			name:    "non-existent task",
			id:      999,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := storage.DeleteTask(tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("DeleteTask() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestStorage_MarkTaskInProgress(t *testing.T) {
	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	// Add a task first
	addedTask, _ := storage.AddTask("Task to mark")

	tests := []struct {
		name    string
		id      int
		wantErr bool
	}{
		{
			name:    "valid mark",
			id:      addedTask.ID,
			wantErr: false,
		},
		{
			name:    "non-existent task",
			id:      999,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			markedTask, err := storage.MarkTaskInProgress(tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("MarkTaskInProgress() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && markedTask.Status != task.StatusInProgress {
				t.Errorf("MarkTaskInProgress() Status = %v, want %v", markedTask.Status, task.StatusInProgress)
			}
		})
	}
}

func TestStorage_MarkTaskDone(t *testing.T) {
	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	// Add a task first
	addedTask, _ := storage.AddTask("Task to mark done")

	tests := []struct {
		name    string
		id      int
		wantErr bool
	}{
		{
			name:    "valid mark",
			id:      addedTask.ID,
			wantErr: false,
		},
		{
			name:    "non-existent task",
			id:      999,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			markedTask, err := storage.MarkTaskDone(tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("MarkTaskDone() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && markedTask.Status != task.StatusDone {
				t.Errorf("MarkTaskDone() Status = %v, want %v", markedTask.Status, task.StatusDone)
			}
		})
	}
}

func TestStorage_ListTasks(t *testing.T) {
	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	// Add tasks with different statuses
	storage.AddTask("Todo task")
	task2, _ := storage.AddTask("In progress task")
	storage.MarkTaskInProgress(task2.ID)
	task3, _ := storage.AddTask("Done task")
	storage.MarkTaskDone(task3.ID)

	tests := []struct {
		name         string
		statusFilter string
		wantCount    int
		wantErr      bool
	}{
		{
			name:         "list all",
			statusFilter: "",
			wantCount:    3,
			wantErr:      false,
		},
		{
			name:         "list todo",
			statusFilter: "todo",
			wantCount:    1,
			wantErr:      false,
		},
		{
			name:         "list in-progress",
			statusFilter: "in-progress",
			wantCount:    1,
			wantErr:      false,
		},
		{
			name:         "list done",
			statusFilter: "done",
			wantCount:    1,
			wantErr:      false,
		},
		{
			name:         "invalid status",
			statusFilter: "invalid",
			wantCount:    0,
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tasks, err := storage.ListTasks(tt.statusFilter)
			if (err != nil) != tt.wantErr {
				t.Errorf("ListTasks() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(tasks) != tt.wantCount {
				t.Errorf("ListTasks() count = %v, want %v", len(tasks), tt.wantCount)
			}
		})
	}
}

func TestStorage_LoadAndSave(t *testing.T) {
	storage, cleanup := setupTestStorage(t)
	defer cleanup()

	// Test that file is created automatically
	store, err := storage.Load()
	if err != nil {
		t.Errorf("Load() error = %v", err)
		return
	}

	if store.NextID != 1 {
		t.Errorf("Load() NextID = %v, want 1", store.NextID)
	}

	// Add a task and verify persistence
	storage.AddTask("Persistence test")

	// Load again to verify data was saved
	store2, err := storage.Load()
	if err != nil {
		t.Errorf("Load() after save error = %v", err)
		return
	}

	if len(store2.Tasks) != 1 {
		t.Errorf("Load() after save task count = %v, want 1", len(store2.Tasks))
	}
}
