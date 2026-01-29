package main

import (
	"encoding/json"
	"os"
)

const filename = "todos.json"

func loadTasks() (TaskList, error) {
	var taskList TaskList

	data, err := os.ReadFile(filename)

	if err != nil {
		if os.IsNotExist(err) {
			return TaskList{Tasks: []Task{}}, nil
		}
		return taskList, err
	}

	err = json.Unmarshal(data, &taskList)
	return taskList, err
}

func saveTasks(taskList TaskList) error {
	data, err := json.MarshalIndent(taskList, "", "  ")

	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}