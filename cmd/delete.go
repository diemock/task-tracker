package cmd

import (
	"fmt"
	"github.com/diemock/go-task-tracker/storage"
	"strconv"
)

func HandleDelete(args []string) {
	tasks, err := storage.LoadTasks()
	if err != nil {
		err := fmt.Errorf("error loading tasks: %v", err)
		fmt.Println(err)
		return
	}

	for i, task := range tasks {
		if strconv.Itoa(task.ID) == args[0] {
			tasks = append(tasks[:i], tasks[i+1:]...)
			if err := storage.SaveTasks(tasks); err != nil {
				fmt.Printf("error after deleting task: %v\n", err)
			}
			fmt.Printf("deleteding succesfull: (ID:%d) %s\n", task.ID, task.Description)
			return
		}

	}
	fmt.Println("No task found")
}
