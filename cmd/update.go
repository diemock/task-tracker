package cmd

import (
	"fmt"
	"github.com/diemock/go-task-tracker/storage"
	"strings"
)

func HandleUpdate(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: done <TASK_ID>")
		return
	}

	tasks, err := storage.LoadTasks()
	if err != nil {
		err := fmt.Errorf("error loading tasks: %v", err)
		fmt.Println(err)
		return
	}

	task, err := storage.FindTask(tasks, args[0])
	if err != nil {
		fmt.Printf("Error finding task: %v\n", err)
	}
	task.Description = strings.Join(args[1:], " ")
	if err := storage.SaveTask(task, tasks); err != nil {
		fmt.Printf("Save after setting desc: %v\n", err)
		return
	}
	fmt.Printf("changing description: (ID:%d) %s [%s]\n", task.ID, task.Description, task.Status)
}
