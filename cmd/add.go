package cmd

import (
	"fmt"
	"github.com/diemock/go-task-tracker/models"
	"github.com/diemock/go-task-tracker/storage"
	"strings"
	"time"
)

func HandleAdd(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: add <TASK DESCRIPTION> [--due-date YYYY-MM-DD]")
		return
	}

	var dueDateStr string
	var descParts []string

	for i := 0; i < len(args); i++ {
		if args[i] == "--due-date" && i+1 < len(args) {
			dueDateStr = args[i+1]
			i++ // пропустить значение
		} else {
			descParts = append(descParts, args[i])
		}
	}

	if len(descParts) == 0 {
		fmt.Println("No description provided")
		return
	}

	desc := strings.Join(descParts, " ")

	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}

	var due *time.Time
	if dueDateStr != "" {
		d, err := time.Parse("2006-01-02", dueDateStr)
		if err != nil {
			fmt.Println("Invalid due date format. Use YYYY-MM-DD.")
			return
		}
		due = &d
	}

	task := models.Task{
		ID:          storage.LastId(tasks) + 1,
		Description: desc,
		Status:      "todo",
		Created:     time.Now(),
		Due:         due,
	}

	tasks = append(tasks, task)
	if err := storage.SaveTasks(tasks); err != nil {
		fmt.Println("Error saving tasks:", err)
		return
	}

	fmt.Printf("Added task: (ID:%d) %s [%s]\n", task.ID, task.Description, task.Status)
}
