# Task Tracker CLI

A command-line interface application for tracking tasks, built with Go. This project implements the [Task Tracker](https://roadmap.sh/projects/task-tracker) challenge from roadmap.sh.

## Features

- Add, update, and delete tasks
- Mark tasks as in-progress or done
- List all tasks or filter by status
- Color-coded output for better readability
- Table-formatted task lists
- Persistent storage using JSON file
- Comprehensive error handling
- Full unit test coverage

## Installation

### Prerequisites

- Go 1.16 or higher

### Build from Source

1. Clone the repository:
```bash
git clone https://github.com/diat01/task-tracker.git
cd task-tracker
```

2. Build the application:
```bash
go build -o task-cli
```

3. (Optional) Install globally:
```bash
go install
```

## Usage

### Commands

#### Add a Task
Add a new task with a description:
```bash
./task-cli add "Buy groceries"
./task-cli add "Complete project documentation"
```

#### Update a Task
Update an existing task's description:
```bash
./task-cli update 1 "Buy groceries and cook dinner"
```

#### Delete a Task
Remove a task by its ID:
```bash
./task-cli delete 1
```

#### Mark Task as In-Progress
Change a task's status to in-progress:
```bash
./task-cli mark-in-progress 1
```

#### Mark Task as Done
Mark a task as completed:
```bash
./task-cli mark-done 1
```

#### List Tasks
List all tasks:
```bash
./task-cli list
```

List tasks filtered by status:
```bash
./task-cli list todo
./task-cli list in-progress
./task-cli list done
```

#### Help
Display usage information:
```bash
./task-cli help
```

## Project Structure

```
task-tracker/
├── main.go                      # Entry point
├── go.mod                       # Go module definition
├── go.sum                       # Dependency checksums
├── tasks.json                   # Task storage (auto-generated)
├── pkg/
│   ├── task/
│   │   ├── task.go             # Task model and business logic
│   │   └── task_test.go        # Task unit tests
│   ├── storage/
│   │   ├── storage.go          # JSON file operations
│   │   └── storage_test.go     # Storage unit tests
│   └── commands/
│       ├── commands.go         # CLI command handlers
│       └── commands_test.go    # Command unit tests
└── README.md                    # Documentation
```

## Task Properties

Each task includes the following properties:

- **id**: Unique identifier (auto-incremented)
- **description**: Task description
- **status**: Current status (todo, in-progress, or done)
- **createdAt**: Timestamp when the task was created
- **updatedAt**: Timestamp when the task was last modified

## Data Storage

Tasks are stored in a JSON file (`tasks.json`) in the project directory. The file is automatically created if it doesn't exist. The storage format is:

```json
{
  "tasks": [
    {
      "id": 1,
      "description": "Buy groceries",
      "status": "todo",
      "createdAt": "2025-10-23T10:30:00Z",
      "updatedAt": "2025-10-23T10:30:00Z"
    }
  ],
  "nextId": 2
}
```

## Development

### Running Tests

Run all unit tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

Run tests with verbose output:
```bash
go test -v ./...
```

### Building

Build for your current platform:
```bash
go build -o task-cli
```

Build for specific platforms:
```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o task-cli.exe

# Linux
GOOS=linux GOARCH=amd64 go build -o task-cli

# macOS
GOOS=darwin GOARCH=amd64 go build -o task-cli
```

## Dependencies

- [fatih/color](https://github.com/fatih/color) - Color output for terminal

## Technical Details

- Pure Go implementation using only the standard library for core functionality
- Modular architecture with separation of concerns
- Color-coded status output (white for todo, yellow for in-progress, green for done)
- Table-formatted output for easy reading
- Comprehensive error handling and input validation
- Unit tests for all major components

## Error Handling

The application handles various error scenarios:

- Invalid command arguments
- Missing or corrupted data file
- Invalid task IDs
- Empty task descriptions
- Invalid status filters

## License

This project is open source and available under the MIT License.

## Author

Built as part of the roadmap.sh backend projects.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
