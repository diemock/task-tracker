package cmd

import (
	"flag"
	"fmt"
	"github.com/diemock/go-task-tracker/storage"
	"strings"
)

func HandleList(args []string) {
	tasks, err := storage.LoadTasks()
	if err != nil {
		err := fmt.Errorf("error loading tasks: %v", err)
		fmt.Println(err)
		return
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	fs := flag.NewFlagSet("list", flag.ExitOnError)
	showAll := fs.Bool("all", false, "Show all tasks")
	statusFilter := fs.String("status", "", "Filter tasks by status")
	_ = fs.Parse(args)

	if *statusFilter == "" && !*showAll {
		*showAll = true
	}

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
