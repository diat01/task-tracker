package commands

import (
	"os"
	"testing"

	"github.com/diat01/task-tracker/internal/storage"
)

func setupTestCommander(t *testing.T) (*Commander, func()) {
	tmpFile := "test_commands_tasks.json"
	store := storage.NewStorage(tmpFile)
	commander := NewCommander(store)

	cleanup := func() {
		os.Remove(tmpFile)
	}

	return commander, cleanup
}

func TestCommander_Add(t *testing.T) {
	commander, cleanup := setupTestCommander(t)
	defer cleanup()

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "valid add",
			args:    []string{"Test", "task", "description"},
			wantErr: false,
		},
		{
			name:    "empty args",
			args:    []string{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := commander.Add(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("Add() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCommander_Update(t *testing.T) {
	commander, cleanup := setupTestCommander(t)
	defer cleanup()

	// Add a task first
	commander.Add([]string{"Original", "task"})

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "valid update",
			args:    []string{"1", "Updated", "task"},
			wantErr: false,
		},
		{
			name:    "missing args",
			args:    []string{"1"},
			wantErr: true,
		},
		{
			name:    "invalid id",
			args:    []string{"invalid", "description"},
			wantErr: true,
		},
		{
			name:    "non-existent task",
			args:    []string{"999", "description"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := commander.Update(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCommander_Delete(t *testing.T) {
	commander, cleanup := setupTestCommander(t)
	defer cleanup()

	// Add a task first
	commander.Add([]string{"Task", "to", "delete"})

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "valid delete",
			args:    []string{"1"},
			wantErr: false,
		},
		{
			name:    "missing id",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "invalid id",
			args:    []string{"invalid"},
			wantErr: true,
		},
		{
			name:    "non-existent task",
			args:    []string{"999"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := commander.Delete(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCommander_MarkInProgress(t *testing.T) {
	commander, cleanup := setupTestCommander(t)
	defer cleanup()

	// Add a task first
	commander.Add([]string{"Task", "to", "mark"})

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "valid mark",
			args:    []string{"1"},
			wantErr: false,
		},
		{
			name:    "missing id",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "invalid id",
			args:    []string{"invalid"},
			wantErr: true,
		},
		{
			name:    "non-existent task",
			args:    []string{"999"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := commander.MarkInProgress(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("MarkInProgress() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCommander_MarkDone(t *testing.T) {
	commander, cleanup := setupTestCommander(t)
	defer cleanup()

	// Add a task first
	commander.Add([]string{"Task", "to", "mark", "done"})

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "valid mark done",
			args:    []string{"1"},
			wantErr: false,
		},
		{
			name:    "missing id",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "invalid id",
			args:    []string{"invalid"},
			wantErr: true,
		},
		{
			name:    "non-existent task",
			args:    []string{"999"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := commander.MarkDone(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("MarkDone() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCommander_List(t *testing.T) {
	commander, cleanup := setupTestCommander(t)
	defer cleanup()

	// Add tasks with different statuses
	commander.Add([]string{"Todo", "task"})
	commander.Add([]string{"In", "progress", "task"})
	commander.MarkInProgress([]string{"2"})
	commander.Add([]string{"Done", "task"})
	commander.MarkDone([]string{"3"})

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "list all",
			args:    []string{},
			wantErr: false,
		},
		{
			name:    "list todo",
			args:    []string{"todo"},
			wantErr: false,
		},
		{
			name:    "list in-progress",
			args:    []string{"in-progress"},
			wantErr: false,
		},
		{
			name:    "list done",
			args:    []string{"done"},
			wantErr: false,
		},
		{
			name:    "invalid status",
			args:    []string{"invalid"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := commander.List(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("List() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCommander_Execute(t *testing.T) {
	commander, cleanup := setupTestCommander(t)
	defer cleanup()

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "help command",
			args:    []string{"help"},
			wantErr: false,
		},
		{
			name:    "unknown command",
			args:    []string{"unknown"},
			wantErr: true,
		},
		{
			name:    "no arguments",
			args:    []string{},
			wantErr: false, // Should show help
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := commander.Execute(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
