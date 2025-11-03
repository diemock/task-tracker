package storage

import (
	"encoding/json"
	"fmt"
	"github.com/diemock/go-task-tracker/models"
	"os"
	"strconv"
)

var storagePath = "tasks.json"

func SetStoragePath(path string) {
	storagePath = path
}

func FindTask(tasks []models.Task, id string) (models.Task, error) {
	for _, task := range tasks {
		if strconv.Itoa(task.ID) == id {
			return task, nil
		}
	}
	return models.Task{}, fmt.Errorf("task not found")
}

func LastId(tasks []models.Task) int {
	if len(tasks) == 0 {
		return 0
	}
	return tasks[len(tasks)-1].ID
}

func LoadTasksFromFile(path string) ([]models.Task, error) {
	data, err := os.ReadFile(path)

	if os.IsNotExist(err) {
		return []models.Task{}, nil
	}

	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return []models.Task{}, nil
	}

	var tasks []models.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func LoadTasks() ([]models.Task, error) {
	return LoadTasksFromFile(storagePath)
}

func SaveTask(updated models.Task, tasks []models.Task) error {
	for i, task := range tasks {
		if task.ID == updated.ID {
			tasks[i].Status = updated.Status
			tasks[i].Description = updated.Description
			tasks[i].Due = updated.Due
		}
	}
	return SaveTasks(tasks)
}

func SaveTasks(tasks []models.Task) error {
	return SaveTasksFromFile(tasks, storagePath)
}
func SaveTasksFromFile(tasks []models.Task, path string) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
