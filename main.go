package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Task struct {
	ID          int
	Description string
	Status      string
	Created     time.Time
}

var tasks []Task

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("No arguments detected")
		return
	}

	switch strings.ToLower(args[0]) {
	case "add":
		desc := strings.Join(args[1:], " ")
		task := Task{
			ID:          len(tasks) + 1,
			Description: desc,
			Status:      "todo",
			Created:     time.Now(),
		}
		tasks = append(tasks, task)
		fmt.Printf("Added task: (ID:%d) %s [%s]\n", task.ID, task.Description, task.Status)
	case "list":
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

/*func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		input := scanner.Text()
		fields := strings.Fields(input)

		if len(fields) == 0 {
			continue
		}

		switch strings.ToLower(fields[0]) {
		case "add":
			desc := strings.Join(fields[1:], " ")
			task := Task{
				ID:          len(tasks) + 1,
				Description: desc,
				Status:      "todo",
				Created:     time.Now(),
			}
			tasks = append(tasks, task)
			fmt.Printf("Added task: (ID:%d) %s [%s]\n", task.ID, task.Description, task.Status)
		case "list":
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
}*/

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
