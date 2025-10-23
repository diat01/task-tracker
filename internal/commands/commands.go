package commands

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/diat01/task-tracker/internal/storage"
	"github.com/diat01/task-tracker/internal/task"
	"github.com/fatih/color"
)

// Commander handles all CLI commands
type Commander struct {
	storage *storage.Storage
}

// NewCommander creates a new commander instance
func NewCommander(store *storage.Storage) *Commander {
	return &Commander{storage: store}
}

// Execute processes the command line arguments
func (c *Commander) Execute(args []string) error {
	if len(args) == 0 {
		return c.Help()
	}

	command := args[0]

	switch command {
	case "add":
		return c.Add(args[1:])
	case "update":
		return c.Update(args[1:])
	case "delete":
		return c.Delete(args[1:])
	case "mark-in-progress":
		return c.MarkInProgress(args[1:])
	case "mark-done":
		return c.MarkDone(args[1:])
	case "list":
		return c.List(args[1:])
	case "help", "--help", "-h":
		return c.Help()
	default:
		return fmt.Errorf("unknown command: %s. Use 'help' to see available commands", command)
	}
}

// Add creates a new task
func (c *Commander) Add(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("task description is required")
	}

	description := strings.Join(args, " ")
	description = strings.Trim(description, "\"")

	newTask, err := c.storage.AddTask(description)
	if err != nil {
		return err
	}

	color.Green("✓ Task added successfully (ID: %d)", newTask.ID)
	return nil
}

// Update modifies an existing task's description
func (c *Commander) Update(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: update <id> <description>")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid task ID: %s", args[0])
	}

	description := strings.Join(args[1:], " ")
	description = strings.Trim(description, "\"")

	updatedTask, err := c.storage.UpdateTask(id, description)
	if err != nil {
		return err
	}

	color.Green("✓ Task %d updated successfully", updatedTask.ID)
	return nil
}

// Delete removes a task
func (c *Commander) Delete(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("task ID is required")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid task ID: %s", args[0])
	}

	if err := c.storage.DeleteTask(id); err != nil {
		return err
	}

	color.Green("✓ Task %d deleted successfully", id)
	return nil
}

// MarkInProgress changes a task's status to in-progress
func (c *Commander) MarkInProgress(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("task ID is required")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid task ID: %s", args[0])
	}

	updatedTask, err := c.storage.MarkTaskInProgress(id)
	if err != nil {
		return err
	}

	color.Yellow("✓ Task %d marked as in-progress", updatedTask.ID)
	return nil
}

// MarkDone changes a task's status to done
func (c *Commander) MarkDone(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("task ID is required")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid task ID: %s", args[0])
	}

	updatedTask, err := c.storage.MarkTaskDone(id)
	if err != nil {
		return err
	}

	color.Green("✓ Task %d marked as done", updatedTask.ID)
	return nil
}

// List displays all tasks or filtered by status
func (c *Commander) List(args []string) error {
	var statusFilter string
	if len(args) > 0 {
		statusFilter = args[0]
	}

	tasks, err := c.storage.ListTasks(statusFilter)
	if err != nil {
		return err
	}

	if len(tasks) == 0 {
		if statusFilter == "" {
			color.Yellow("No tasks found.")
		} else {
			color.Yellow("No tasks found with status: %s", statusFilter)
		}
		return nil
	}

	// Print header
	c.printTableHeader()

	// Print tasks
	for _, t := range tasks {
		c.printTask(t)
	}

	fmt.Println(strings.Repeat("-", 100))
	color.Cyan("Total: %d task(s)", len(tasks))

	return nil
}

// printTableHeader prints the table header
func (c *Commander) printTableHeader() {
	fmt.Println(strings.Repeat("-", 100))
	header := fmt.Sprintf("%-5s | %-12s | %-50s | %-20s", "ID", "STATUS", "DESCRIPTION", "UPDATED")
	color.Cyan(header)
	fmt.Println(strings.Repeat("-", 100))
}

// printTask prints a single task row with color coding
func (c *Commander) printTask(t *task.Task) {
	// Truncate description if too long
	desc := t.Description
	if len(desc) > 50 {
		desc = desc[:47] + "..."
	}

	// Format updated time
	updatedAt := t.UpdatedAt.Format("2006-01-02 15:04")

	// Color code based on status
	row := fmt.Sprintf("%-5d | %-12s | %-50s | %-20s", t.ID, t.Status, desc, updatedAt)

	switch t.Status {
	case task.StatusTodo:
		color.White(row)
	case task.StatusInProgress:
		color.Yellow(row)
	case task.StatusDone:
		color.Green(row)
	}
}

// Help displays usage information
func (c *Commander) Help() error {
	fmt.Println()
	color.Cyan("Task Tracker CLI - Manage your tasks from the command line")
	fmt.Println()
	color.White("USAGE:")
	fmt.Println("  task-cli <command> [arguments]")
	fmt.Println()
	color.White("COMMANDS:")
	fmt.Println("  add <description>              Add a new task")
	fmt.Println("  update <id> <description>      Update a task's description")
	fmt.Println("  delete <id>                    Delete a task")
	fmt.Println("  mark-in-progress <id>          Mark a task as in-progress")
	fmt.Println("  mark-done <id>                 Mark a task as done")
	fmt.Println("  list [status]                  List all tasks or filter by status")
	fmt.Println("                                 Status options: todo, in-progress, done")
	fmt.Println("  help                           Show this help message")
	fmt.Println()
	color.White("EXAMPLES:")
	fmt.Println("  task-cli add \"Buy groceries\"")
	fmt.Println("  task-cli update 1 \"Buy groceries and cook dinner\"")
	fmt.Println("  task-cli delete 1")
	fmt.Println("  task-cli mark-in-progress 1")
	fmt.Println("  task-cli mark-done 1")
	fmt.Println("  task-cli list")
	fmt.Println("  task-cli list done")
	fmt.Println("  task-cli list in-progress")
	fmt.Println()
	return nil
}
