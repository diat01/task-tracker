package task

import (
	"testing"
	"time"
)

func TestNewTask(t *testing.T) {
	tests := []struct {
		name        string
		id          int
		description string
		wantErr     bool
	}{
		{
			name:        "valid task",
			id:          1,
			description: "Test task",
			wantErr:     false,
		},
		{
			name:        "empty description",
			id:          1,
			description: "",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := NewTask(tt.id, tt.description)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewTask() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if task.ID != tt.id {
					t.Errorf("NewTask() ID = %v, want %v", task.ID, tt.id)
				}
				if task.Description != tt.description {
					t.Errorf("NewTask() Description = %v, want %v", task.Description, tt.description)
				}
				if task.Status != StatusTodo {
					t.Errorf("NewTask() Status = %v, want %v", task.Status, StatusTodo)
				}
			}
		})
	}
}

func TestTask_UpdateDescription(t *testing.T) {
	task, _ := NewTask(1, "Original description")

	tests := []struct {
		name        string
		description string
		wantErr     bool
	}{
		{
			name:        "valid update",
			description: "Updated description",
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
			originalUpdatedAt := task.UpdatedAt
			time.Sleep(time.Millisecond) // Ensure time difference

			err := task.UpdateDescription(tt.description)
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateDescription() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if task.Description != tt.description {
					t.Errorf("UpdateDescription() Description = %v, want %v", task.Description, tt.description)
				}
				if !task.UpdatedAt.After(originalUpdatedAt) {
					t.Errorf("UpdateDescription() did not update UpdatedAt timestamp")
				}
			}
		})
	}
}

func TestTask_MarkInProgress(t *testing.T) {
	task, _ := NewTask(1, "Test task")
	originalUpdatedAt := task.UpdatedAt
	time.Sleep(time.Millisecond)

	task.MarkInProgress()

	if task.Status != StatusInProgress {
		t.Errorf("MarkInProgress() Status = %v, want %v", task.Status, StatusInProgress)
	}
	if !task.UpdatedAt.After(originalUpdatedAt) {
		t.Errorf("MarkInProgress() did not update UpdatedAt timestamp")
	}
}

func TestTask_MarkDone(t *testing.T) {
	task, _ := NewTask(1, "Test task")
	originalUpdatedAt := task.UpdatedAt
	time.Sleep(time.Millisecond)

	task.MarkDone()

	if task.Status != StatusDone {
		t.Errorf("MarkDone() Status = %v, want %v", task.Status, StatusDone)
	}
	if !task.UpdatedAt.After(originalUpdatedAt) {
		t.Errorf("MarkDone() did not update UpdatedAt timestamp")
	}
}

func TestIsValidStatus(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   bool
	}{
		{
			name:   "valid todo",
			status: "todo",
			want:   true,
		},
		{
			name:   "valid in-progress",
			status: "in-progress",
			want:   true,
		},
		{
			name:   "valid done",
			status: "done",
			want:   true,
		},
		{
			name:   "invalid status",
			status: "invalid",
			want:   false,
		},
		{
			name:   "empty status",
			status: "",
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidStatus(tt.status); got != tt.want {
				t.Errorf("IsValidStatus() = %v, want %v", got, tt.want)
			}
		})
	}
}
