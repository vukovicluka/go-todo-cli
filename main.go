package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: todo [command]")
		fmt.Println("Commands: add, list, complete, delete")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "add":
		fmt.Println("Adding a task...")
		addTask()
	case "list":
		listTasks()
	case "complete":
		fmt.Println("Completing a task...")
		completeTask()
	case "delete": 
		fmt.Println("Deleting a task...")
		deleteTask()
	default:
		fmt.Println("Unknown command: ", command)
		os.Exit(1)
	}
}

func addTask() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: todo add <description>")
		os.Exit(1)
	}

	description := strings.Join(os.Args[2:], " ")

	taskList, err := loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks: ", err)
		os.Exit(1)
	}

	newID := 1
	for _, task := range taskList.Tasks {
		if task.ID >= newID {
			newID = task.ID + 1
		}
	}

	newTask := Task{
		ID:				newID,
		Description: 	description,
		Completed: 		false,
		CreatedAt: 		time.Now(),
	}

	taskList.Tasks = append(taskList.Tasks, newTask)

	err = saveTasks(taskList)
	if err != nil {
		fmt.Println("Error saving tasks: ", err)
		os.Exit(1)
	}

	fmt.Printf("Added task #%d: %s\n", newID, description)
}

func listTasks() {
	taskList, err := loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks: ", err)
		os.Exit(1)
	}

	if len(taskList.Tasks) == 0 {
		fmt.Println("No tasks yet! Add one with: todo add <description>")
		return
	}

	fmt.Println("\nYour TODO list:")
	fmt.Println("-----------------")
	for _, task := range taskList.Tasks {
		status := "[ ]"
		if task.Completed {
			status = "[x]"
		}
		fmt.Printf("%s #%d: %s\n", status, task.ID, task.Description)
	}
	fmt.Println()
}

func completeTask() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: todo complete <id>")
		os.Exit(1)
	}

	id, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println("Invalid task ID")
		os.Exit(1)
	}

	taskList, err := loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks: ", err)
	}

	found := false
	for i, task := range taskList.Tasks {
		if task.ID == id {
			taskList.Tasks[i].Completed = !task.Completed
			found = true
			fmt.Printf("Completed task #%d: %s\n", id, task.Description)
			break
		}
	}

	if !found {
		fmt.Printf("Task #%d not found \n", id)
		os.Exit(1)
	}

	err = saveTasks(taskList)
	if err != nil {
		fmt.Println("Error saving tasks: ", err)
		os.Exit(1)
	}
}

func deleteTask() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: todo delete <id>")
		os.Exit(1)
	}

	id, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println("Invalid task ID")
		os.Exit(1)
	}

	taskList, err := loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks: ", err)
		os.Exit(1)
	}

	found := false
	for i, task := range taskList.Tasks {
		if task.ID == id {
			taskList.Tasks = append(taskList.Tasks[:i], taskList.Tasks[i+1:]...)
			found = true
			fmt.Printf("Deleted task #%d: %s\n", id, task.Description)
			break
		}
	}

	if !found {
		fmt.Printf("Task #%d not found\n", id)
		os.Exit(1)
	}

	err = saveTasks(taskList)
	if err != nil {
		fmt.Println("Error saving tasks: ", err)
		os.Exit(1)
	}
}