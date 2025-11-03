package cmd_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/diemock/go-task-tracker/cmd"
	"github.com/diemock/go-task-tracker/storage"
)

func TestHandleAddCreatesTaskInFile(t *testing.T) {

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "tasks.json")

	storage.SetStoragePath(testFile)

	cmd.HandleAdd([]string{"Test task", "--due-date", "2026-01-01"})

	tasks, err := storage.LoadTasks()
	if err != nil {
		t.Fatalf("failed to load tasks: %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}

	task := tasks[0]
	if task.Description != "Test task" {
		t.Errorf("expected description 'Test task', got %q", task.Description)
	}

	if task.Status != "todo" {
		t.Errorf("expected status 'todo', got %q", task.Status)
	}

	if task.Due == nil {
		t.Fatal("expected due date to be set, got nil")
	}

	expectedDate, _ := time.Parse("2006-01-02", "2026-01-01")
	if !task.Due.Equal(expectedDate) {
		t.Errorf("expected due %v, got %v", expectedDate, *task.Due)
	}
}
