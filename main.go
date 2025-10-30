package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Created     time.Time `json:"created"`
}

//var tasks []Task

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("No arguments detected")
		return
	}

	tasks, err := loadTasks()
	if err != nil {
		err := fmt.Errorf("error loading tasks: %v", err)
		fmt.Println(err)
		return
	}

	switch strings.ToLower(args[0]) {
	case "add":
		if len(args) < 2 {
			fmt.Println("Pls use: add <TASK DESCRIPTION>")
			return
		}

		desc := strings.Join(args[1:], " ")
		task := Task{
			ID:          len(tasks) + 1,
			Description: desc,
			Status:      "todo",
			Created:     time.Now(),
		}
		tasks = append(tasks, task)
		if err := saveTasks(tasks); err != nil {
			fmt.Printf("Error saving tasks: %v\n", err)
			return
		}
		fmt.Printf("Added task: (ID:%d) %s [%s]\n", task.ID, task.Description, task.Status)

	case "list":
		if len(args) < 1 {
			fmt.Println("no tasks found")
			return
		}

		for _, task := range tasks {
			status := statusString(task.Status)
			fmt.Printf("%s %d. %s — %s\n",
				status,
				task.ID,

				task.Description,
				task.Created.Format("02.01.2006"),
			)
		}
	default:
		fmt.Println("Invalid command")

	}
}

func statusString(status string) string {
	switch status {
	case "todo":
		return "[ ]"
	case "done":
		return "[x]"
	default:
		return "[ ]"

	}
}

func loadTasks() ([]Task, error) {
	file, err := os.Open("tasks.json")

	if os.IsNotExist(err) {
		return []Task{}, nil
	}

	if err != nil {
		return nil, err
	}
	defer file.Close()

	var tasks []Task
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func saveTasks(tasks []Task) error {
	var file, err = os.Create("tasks.json")
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(tasks)
	if err != nil {
		return err
	}
	return nil
}
