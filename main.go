package main

import (
	"os"

	"github.com/diat01/task-tracker/internal/commands"
	"github.com/diat01/task-tracker/internal/storage"
	"github.com/fatih/color"
)

func main() {
	// Create storage instance
	store := storage.NewStorage("tasks.json")

	// Create commander instance
	commander := commands.NewCommander(store)

	// Execute command with arguments (excluding program name)
	if err := commander.Execute(os.Args[1:]); err != nil {
		color.Red("Error: %s", err.Error())
		os.Exit(1)
	}
}
