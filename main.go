package main

import (
	"bufio"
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
			fmt.Printf("Added task %v\n", task.Description)
		case "list":
			for _, task := range tasks {
				fmt.Printf("ID%d, %s.\n %s — %s\n",
					task.ID,
					task.Status,
					task.Description,
					task.Created.Format("02.01.2006"),
				)
			}
		default:
			fmt.Println("Invalid command")

		}
	}
}
