package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"taskmanagement/manager"
	"taskmanagement/storage"
	"time"
)

// Menu options as constants
const (
	OptionAddTask      = 1
	OptionListTasks    = 2
	OptionViewTask     = 3
	OptionCompleteTask = 4
	OptionDeleteTask   = 5
	OptionExit         = 6
)

const (
	dataFileName = "tasks.json"
	saveTimeout  = 5 * time.Second
)

func main() {
	// Initialize storage and manager
	fileStorage := storage.NewFileStorage(dataFileName)
	taskManager, err := manager.NewManager(fileStorage)
	if err != nil {
		fmt.Printf("Error initializing task manager: %v\n", err)
		os.Exit(1)
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=================================")
	fmt.Println("   Task Management System")
	fmt.Println("=================================")

	for {
		printMenu()
		choice := readInt(reader, "Enter your choice: ")

		switch choice {
		case OptionAddTask:
			handleAddTask(reader, taskManager)
		case OptionListTasks:
			handleListTasks(taskManager)
		case OptionViewTask:
			handleViewTask(reader, taskManager)
		case OptionCompleteTask:
			handleCompleteTask(reader, taskManager)
		case OptionDeleteTask:
			handleDeleteTask(reader, taskManager)
		case OptionExit:
			handleExit(taskManager)
			return
		default:
			fmt.Println("Invalid option. Please try again.")
		}
		fmt.Println()
	}
}

func printMenu() {
	fmt.Println("\n--- Menu ---")
	fmt.Printf("%d. Add Task\n", OptionAddTask)
	fmt.Printf("%d. List All Tasks\n", OptionListTasks)
	fmt.Printf("%d. View Task by ID\n", OptionViewTask)
	fmt.Printf("%d. Complete Task\n", OptionCompleteTask)
	fmt.Printf("%d. Delete Task\n", OptionDeleteTask)
	fmt.Printf("%d. Exit\n", OptionExit)
}

func handleAddTask(reader *bufio.Reader, m *manager.Manager) {
	fmt.Print("Enter task title: ")
	title, _ := reader.ReadString('\n')
	title = strings.TrimSpace(title)

	task, err := m.AddTask(title)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Task added successfully: %s\n", task)

	// Save asynchronously - non-blocking
	saveAsync(m)
}

func handleListTasks(m *manager.Manager) {
	tasks := m.ListTasks()
	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	fmt.Println("\n--- All Tasks ---")
	for _, t := range tasks {
		fmt.Println(t)
	}
	fmt.Printf("\nTotal: %d task(s)\n", len(tasks))
}

func handleViewTask(reader *bufio.Reader, m *manager.Manager) {
	id := readInt(reader, "Enter task ID: ")

	task, err := m.GetTask(id)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("\n--- Task Details ---")
	fmt.Println(task)
}

func handleCompleteTask(reader *bufio.Reader, m *manager.Manager) {
	id := readInt(reader, "Enter task ID to complete: ")

	err := m.CompleteTask(id)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Task marked as completed!")

	// Save asynchronously - non-blocking
	saveAsync(m)
}

func handleDeleteTask(reader *bufio.Reader, m *manager.Manager) {
	id := readInt(reader, "Enter task ID to delete: ")

	err := m.DeleteTask(id)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Task deleted successfully!")

	// Save asynchronously - non-blocking
	saveAsync(m)
}

func handleExit(m *manager.Manager) {
	fmt.Println("Saving tasks...")

	// Use synchronous save with timeout on exit to ensure data is persisted
	err := m.SaveWithTimeout(saveTimeout)
	if err != nil {
		fmt.Printf("Warning: Error saving tasks: %v\n", err)
	} else {
		fmt.Println("Tasks saved successfully!")
	}

	fmt.Println("Goodbye!")
}

// saveAsync performs async save and handles the result in a separate goroutine
func saveAsync(m *manager.Manager) {
	resultChan := m.SaveAsync()

	// Handle result in background - non-blocking for user input
	go func() {
		select {
		case err := <-resultChan:
			if err != nil {
				fmt.Printf("\n[Background] Error saving tasks: %v\n", err)
			}
		case <-time.After(saveTimeout):
			fmt.Println("\n[Background] Save operation timed out")
		}
	}()
}

// readInt reads an integer from the user
func readInt(reader *bufio.Reader, prompt string) int {
	for {
		fmt.Print(prompt)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		num, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Please enter a valid number.")
			continue
		}
		return num
	}
}
