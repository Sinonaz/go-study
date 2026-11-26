package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"os"
	"strings"
)

type Task struct {
	Name     string
	Status   string
	Priority string
}

const (
	StatusTodo       = "todo"
	StatusInProgress = "in_progress"
	StatusDone       = "done"

	PriorityLow    = "low"
	PriorityMedium = "medium"
	PriorityHigh   = "high"
)

var taskByID = map[int]Task{}

func addTask(task Task) error {
	if task == (Task{}) || strings.TrimSpace(task.Name) == "" {
		return fmt.Errorf("!!!Error adding task: invalid task")
	}

	for _, t := range taskByID {
		if t.Name == task.Name {
			return fmt.Errorf("!!!Error adding task: task with name %s already exists", task.Name)
		}
	}

	taskByID[len(taskByID)+1] = task
	return nil
}

func changeTask(id int, task Task) error {
	existingTask, ok := taskByID[id]
	if !ok {
		return fmt.Errorf("!!!Error changing task: task with id %d does not exist", id)
	}

	if task.Name != "" {
		existingTask.Name = task.Name
	}
	if task.Status != "" {
		existingTask.Status = task.Status
	}
	if task.Priority != "" {
		existingTask.Priority = task.Priority
	}

	taskByID[id] = existingTask
	return nil
}

func deleteTask(id int) error {
	task, ok := taskByID[id]
	if !ok {
		return fmt.Errorf("!!!Error deleting task: task with id %d does not exist", id)
	}

	if task.Status == StatusInProgress {
		return fmt.Errorf("!!!Error deleting task: task with id %d is in progress and cannot be deleted", id)
	}

	delete(taskByID, id)
	return nil
}

func printTasks(tasks map[int]Task) {
	if tasks == nil {
		tasks = taskByID
	}
	for id, t := range tasks {
		fmt.Println(id, "-", t.Name, "-", t.Status, "-", t.Priority)
	}
}

func getFilteredTasks(filter string, filterValue string) map[int]Task {
	filteredTasks := map[int]Task{}

	for id, t := range taskByID {
		switch filter {
		case "priority":
			if t.Priority == filterValue {
				filteredTasks[id] = t
			}
		case "status":
			if t.Status == filterValue {
				filteredTasks[id] = t
			}
		}
	}
	return filteredTasks
}

func searchTasksByName(name string) map[int]Task {
	query := strings.ToLower(strings.TrimSpace(name))
	result := map[int]Task{}

	for id, t := range taskByID {
		taskName := strings.ToLower(t.Name)
		if strings.Contains(taskName, query) {
			result[id] = t
		}
	}

	return result
}

func startCLI() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Welcome to the Task Manager CLI! v.1")

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("!!!Error reading command:", err)
			}
			return
		}

		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}

		cmd := parts[0]
		args := parts[1:]

		switch cmd {
		case "help":
			fmt.Println("Available commands:")
			fmt.Println("  list <filter> <filterName> - List all tasks by filter if filter and filterName provided")
			fmt.Println("  add <name> <status> <priority> - Add a new task")
			fmt.Println("  change <id> <name> <status> <priority> - Change an existing task. Priority is optional")
			fmt.Println("  delete <id> - Delete a task")
			fmt.Println("  search <name> - Search for a task by name")
			fmt.Println("  exit - Exit the CLI")
		case "exit":
			fmt.Println("Exiting the Task Manager CLI.")
			return
		case "list":
			var list map[int]Task

			if len(args) == 2 {
				filter := strings.ToLower(args[0])
				filterValue := strings.ToLower(args[1])
				isCorrectFilter := filter == "status" || filter == "priority"
				isCorrectFilterValue := filterValue == StatusDone || filterValue == StatusInProgress || filterValue == StatusTodo || filterValue == PriorityHigh || filterValue == PriorityLow || filterValue == PriorityMedium
				if isCorrectFilter && isCorrectFilterValue {
					list = getFilteredTasks(filter, filterValue)
				} else {
					fmt.Println("!!!Error: Wrong arguments for filtering")
					continue
				}
			} else if len(args) == 0 {
				list = nil
			} else {
				fmt.Println("!!!Error: Wrong arguments, type help for instructions")
				continue
			}

			printTasks(list)
		case "add":
			if len(args) < 3 {
				fmt.Println("!!!Error: Usage: add <name> <status> <priority>")
				continue
			}

			task := Task{Name: args[0], Status: args[1], Priority: args[2]}
			if err := addTask(task); err != nil {
				fmt.Println(err)
				continue
			}

			fmt.Println("Task added")
			saveTasks(taskByID, "tasks.gob")
		case "change":
			if len(args) < 3 {
				fmt.Println("!!!Error: Usage: change <id> <name> <status> <priority>, priority is optional")
				continue
			}

			id := 0
			fmt.Sscanf(args[0], "%d", &id)
			if id <= 0 {
				fmt.Println("!!!Error changing task: invalid task ID")
				continue
			}

			priority := ""
			if len(args) > 3 {
				priority = args[3]
			}

			task := Task{Name: args[1], Status: args[2], Priority: priority}
			if err := changeTask(id, task); err != nil {
				fmt.Println(err)
				continue
			}

			fmt.Println("Task changed")
		case "delete":
			if len(args) < 1 {
				fmt.Println("!!!Error: Usage: delete <id>")
				continue
			}

			id := 0
			fmt.Sscanf(args[0], "%d", &id)
			if id <= 0 {
				fmt.Println("!!!Error deleting task: invalid task ID")
				continue
			}

			if err := deleteTask(id); err != nil {
				fmt.Println(err)
				continue
			}

			fmt.Println("Task deleted")
		case "search":
			if len(args) < 1 {
				fmt.Println("!!!Error: Usage: search <name>")
				continue
			}

			name := args[0]
			tasks := searchTasksByName(name)
			if len(tasks) == 0 {
				fmt.Println("Task with name", name, "not found")
			}

			printTasks(tasks)
		default:
			fmt.Println("!!!Error: Unknown command. Type 'help' for a list of available commands.")
		}
	}

}

func saveTasks(tasks map[int]Task, filename string) {
	err := Save(taskByID, "tasks.gob")
	if err != nil {
		fmt.Println("Can not save tasks:", err)
	} else {
		fmt.Println("Tasks saved successfully")
	}
}

func Save(tasks map[int]Task, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}

	encodeErr := gob.NewEncoder(file).Encode(tasks)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	return closeErr
}

func Load(tasks *map[int]Task, filename string) error {
	file, err := os.Open(filename)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}

	var loaded map[int]Task
	decodeErr := gob.NewDecoder(file).Decode(&loaded)
	closeErr := file.Close()
	if decodeErr != nil {
		return decodeErr
	}
	if closeErr != nil {
		return closeErr
	}

	*tasks = loaded
	return nil
}

func main() {
	err := Load(&taskByID, "tasks.gob")
	if err != nil {
		fmt.Println("Cannot load tasks:", err)
		return
	}
	startCLI()
}
