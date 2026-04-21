package modules

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
}

func getTasksPath() string {
	// Try current directory first
	path := filepath.Join("data", "tasks.json")
	if _, err := os.Stat(path); err == nil {
		return path
	}
	// Fallback to home dir
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "peekr", "tasks.json")
}

func GetTasks() ([]Task, error) {
	path := getTasksPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return nil, err
	}

	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	return tasks, err
}

func SaveTasks(tasks []Task) error {
	path := getTasksPath()
	dir := filepath.Dir(path)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		os.MkdirAll(dir, 0755)
	}

	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func AddTask(desc string) error {
	tasks, err := GetTasks()
	if err != nil {
		return err
	}

	id := 1
	if len(tasks) > 0 {
		id = tasks[len(tasks)-1].ID + 1
	}

	tasks = append(tasks, Task{
		ID:          id,
		Description: desc,
		Done:        false,
	})

	return SaveTasks(tasks)
}

func DoneTask(id int) error {
	tasks, err := GetTasks()
	if err != nil {
		return err
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = true
			break
		}
	}

	return SaveTasks(tasks)
}
