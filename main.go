package main

import (
	"fmt"
	"github.com/diemock/go-task-tracker/cmd"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("No arguments detected, use 'help' for usage information")
		return
	}

	switch strings.ToLower(args[0]) {
	case "add":
		cmd.HandleAdd(args[1:])
	case "list":
		cmd.HandleList(args[1:])
	case "done":
		cmd.HandleDone(args[1:])
	case "update":
		cmd.HandleUpdate(args[1:])
	case "delete":
		cmd.HandleDelete(args[1:])
	case "help":
		cmd.HandleHelp(args[1:])

	default:
		fmt.Println("Invalid command")
		cmd.HandleHelp(nil)
	}
}
