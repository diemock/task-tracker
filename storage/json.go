package storage

import (
	"encoding/json"
	"fmt"
	"github.com/diemock/go-task-tracker/models"
	"os"
	"strconv"
)

const fileName = "tasks.json"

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

func LoadTasks() ([]models.Task, error) {
	data, err := os.ReadFile(fileName)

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
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(fileName, data, 0644)
}
