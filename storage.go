package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"
)

type TaskStore struct {
	tasks    []Task
	filePath string
	nextID   int
}

func NewTaskStore(filePath string) (*TaskStore, error) {
	store := &TaskStore{
		filePath: filePath,
		tasks:    make([]Task, 0),
	}
	if err := store.load(); err != nil {
		return nil, fmt.Errorf("Ошибка в загрузке тасков: %w", err)
	}

	for _, task := range store.tasks {
		if task.ID > store.nextID {
			store.nextID = task.ID
		}
	}
	store.nextID++

	return store, nil
}

func (ts *TaskStore) AddTask(title, priority string) (Task, error) {
	task := Task{
		ID:        ts.nextID,
		Title:     title,
		Status:    "В планах",
		Priority:  priority,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	ts.nextID++
	ts.tasks = append(ts.tasks, task)

	if err := ts.save(); err != nil {
		return Task{}, err
	}
	return task, nil
}

func (ts *TaskStore) GetAllTasks() []Task {
	tasks := make([]Task, len(ts.tasks))
	copy(tasks, ts.tasks)

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID < tasks[j].ID
	})

	return tasks
}

func (ts *TaskStore) load() error {
	if _, err := os.Stat(ts.filePath); os.IsNotExist(err) {
		return nil
	}
	file, err := os.ReadFile(ts.filePath)
	if err != nil {
		return fmt.Errorf("Ошибка чтения файла: %w", err)
	}

	if len(file) == 0 {
		return nil
	}

	return json.Unmarshal(file, &ts.tasks)
}

func (ts *TaskStore) save() error {
	data, err := json.MarshalIndent(&ts.tasks, "", " ")
	if err != nil {
		return fmt.Errorf("Ошибка упорядочивания задач: %w", err)
	}
	return os.WriteFile(ts.filePath, data, 0644)
}
