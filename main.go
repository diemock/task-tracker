package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID          int        `json:"id"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Created     time.Time  `json:"created"`
	Due         *time.Time `json:"due"`
}

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("No arguments detected, use 'help' for usage information")
		return
	}

	switch strings.ToLower(args[0]) {
	case "add":
		handleAdd(args[1:])
	case "list":
		handleList(args[1:])
	case "done":
		handleDone(args[1:])
	case "update":
		handleUpdate(args[1:])
	case "delete":
		handleDelete(args[1:])
	case "help":
		handleHelp(args[1:])

	default:
		fmt.Println("Invalid command")
	}
}

func handleAdd(args []string) {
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

	tasks, err := loadTasks()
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

	task := Task{
		ID:          lastId(tasks) + 1,
		Description: desc,
		Status:      "todo",
		Created:     time.Now(),
		Due:         due,
	}

	tasks = append(tasks, task)
	if err := saveTasks(tasks); err != nil {
		fmt.Println("Error saving tasks:", err)
		return
	}

	fmt.Printf("Added task: (ID:%d) %s [%s]\n", task.ID, task.Description, task.Status)
}

func handleList(args []string) {
	tasks, err := loadTasks()
	if err != nil {
		err := fmt.Errorf("error loading tasks: %v", err)
		fmt.Println(err)
		return
	}

	fmt.Println(args)

	fs := flag.NewFlagSet("list", flag.ExitOnError)
	//showAll := fs.Bool("all", true, "Show all tasks")
	statusFilter := fs.String("status", "", "Filter tasks by status")
	_ = fs.Parse(args)

	fmt.Println(*statusFilter)

	for _, task := range tasks {
		if *statusFilter != "" && !strings.EqualFold(*statusFilter, task.Status) {
			continue
		}

		status := statusString(task.Status)
		dateInfo := task.Created.Format("02.01.2006")
		if task.Due != nil {
			dateInfo += fmt.Sprintf(" → due %s", task.Due.Format("02.01.2006"))
		}
		fmt.Printf("%s %d. %s — %s\n",
			status,
			task.ID,

			task.Description,
			dateInfo,
		)

	}
}

func handleDone(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: done <TASK_ID>")
		return
	}

	tasks, err := loadTasks()
	if err != nil {
		err := fmt.Errorf("error loading tasks: %v", err)
		fmt.Println(err)
		return
	}

	task, err := findTask(tasks, args[1])
	if err != nil {
		fmt.Printf("Error finding task: %v\n", err)
	}
	task.Status = "done"

	if err := saveTask(task, tasks); err != nil {
		fmt.Printf("Save after setting done error: %v\n", err)
		return
	}
	fmt.Printf("Done task succes: (ID:%d) %s [%s]\n", task.ID, task.Description, task.Status)
}

func handleUpdate(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: done <TASK_ID>")
		return
	}

	tasks, err := loadTasks()
	if err != nil {
		err := fmt.Errorf("error loading tasks: %v", err)
		fmt.Println(err)
		return
	}

	task, err := findTask(tasks, args[0])
	if err != nil {
		fmt.Printf("Error finding task: %v\n", err)
	}
	task.Description = strings.Join(args[1:], " ")
	if err := saveTask(task, tasks); err != nil {
		fmt.Printf("Save after setting desc: %v\n", err)
		return
	}
	fmt.Printf("changing description: (ID:%d) %s [%s]\n", task.ID, task.Description, task.Status)
}

func handleDelete(args []string) {
	tasks, err := loadTasks()
	if err != nil {
		err := fmt.Errorf("error loading tasks: %v", err)
		fmt.Println(err)
		return
	}

	for i, task := range tasks {
		if strconv.Itoa(task.ID) == args[0] {
			tasks = append(tasks[:i], tasks[i+1:]...)
			if err := saveTasks(tasks); err != nil {
				fmt.Printf("error after deleting task: %v\n", err)
			}
			fmt.Printf("deleteding succesfull: (ID:%d) %s\n", task.ID, task.Description)
			return
		}

	}
	fmt.Println("No task found")
}

func handleHelp(args []string) {
	helpTexts := map[string]string{
		"add": `add <DESC> [--due-date YYYY-MM-DD]
    Adds a new task, due is optional
    Example:
      task-tracker add "blabla" --due-date 2025-11-10`,

		"list": `list [--status todo|done]
    Lists all tasks. Use --status to filter
    Examples:
      task-tracker list --status done`,

		"done": `done <TASK_ID>
    Marks a task as done.
    Example:
      task-tracker done 3`,

		"update": `update <TASK_ID> <NEW DESC>
    Updates the description of an existing task.
    Example:
      task-tracker update 2 "Fix bug in payment API"`,

		"delete": `delete <TASK_ID>
    Deletes a task by ID.
    Example:
      task-tracker delete 4`,

		"help": `help [COMMAND]
    Shows help information.
    Example:
      task-tracker help add`,
	}

	for key := range helpTexts {
		if len(args) > 0 && args[0] != key {
			continue
		}
		fmt.Println(helpTexts[key])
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

func findTask(tasks []Task, id string) (Task, error) {
	for _, task := range tasks {
		if strconv.Itoa(task.ID) == id {
			return task, nil
		}
	}
	return Task{}, fmt.Errorf("task not found")
}

func lastId(tasks []Task) int {
	if len(tasks) == 0 {
		return 0
	}
	return tasks[len(tasks)-1].ID
}

func loadTasks() ([]Task, error) {
	data, err := os.ReadFile("tasks.json")

	if os.IsNotExist(err) {
		return []Task{}, nil
	}

	if err != nil {
		return nil, err
	}

	var tasks []Task

	if len(data) == 0 {
		return []Task{}, nil
	}

	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func saveTask(updated Task, tasks []Task) error {
	for i, task := range tasks {
		if task.ID == updated.ID {
			tasks[i].Status = updated.Status
			tasks[i].Description = updated.Description
			tasks[i].Due = updated.Due
		}
	}
	return saveTasks(tasks)
}

func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile("tasks.json", data, 0644)
}
