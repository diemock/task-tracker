package cmd

import "fmt"

func HandleHelp(args []string) {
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
      task-tracker update 2 "Fix bug"`,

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
