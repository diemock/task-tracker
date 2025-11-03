package storage_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/diemock/go-task-tracker/models"
	"github.com/diemock/go-task-tracker/storage"
)

func TestSaveLoadTasks(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "tasks_test.json")

	due := time.Now().Add(24 * time.Hour)

	tasks := []models.Task{{
		ID:          1,
		Description: "test task",
		Status:      "todo",
		Created:     time.Now(),
		Due:         &due,
	}}

	if err := storage.SaveTasksFromFile(tasks, testFile); err != nil {
		t.Fatalf("failed to save tasks: %v", err)
	}

	loaded, err := storage.LoadTasksFromFile(testFile)
	if err != nil {
		t.Fatalf("failed to load tasks: %v", err)
	}

	if len(loaded) != 1 {
		t.Fatalf("expected 1 task, got %d", len(loaded))
	}

	if loaded[0].Description != "test task" {
		t.Errorf("expected description %q, got %q", "test task", loaded[0].Description)
	}
}
