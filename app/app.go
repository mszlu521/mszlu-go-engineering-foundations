package app

import (
	"example.com/taskdesk/task"
	"fmt"
)

func Add(storage task.Storage, title string, maximum int) (task.Task, error) {
	item, err := task.New(title, maximum)
	if err != nil {
		return task.Task{}, fmt.Errorf("add: %w", err)
	}
	items, err := storage.Load()
	if err != nil {
		return task.Task{}, fmt.Errorf("load tasks: %w", err)
	}
	if err := task.Validate(items); err != nil {
		return task.Task{}, err
	}
	nextID := 1
	for _, existing := range items {
		if existing.ID >= nextID {
			nextID = existing.ID + 1
		}
	}
	if nextID > task.MaxID {
		return task.Task{}, fmt.Errorf("task id limit reached")
	}
	item.ID = nextID
	if err := storage.Save(append(items, item)); err != nil {
		return task.Task{}, fmt.Errorf("save tasks: %w", err)
	}
	return item, nil
}
func Complete(storage task.Storage, id int) error {
	if id < 1 {
		return task.ErrInvalidID
	}
	items, err := storage.Load()
	if err != nil {
		return fmt.Errorf("load tasks: %w", err)
	}
	if err := task.Validate(items); err != nil {
		return err
	}
	for index := range items {
		if items[index].ID != id {
			continue
		}
		if err := items[index].Complete(); err != nil {
			return fmt.Errorf("complete %d: %w", id, err)
		}
		if err := storage.Save(items); err != nil {
			return fmt.Errorf("save tasks: %w", err)
		}
		return nil
	}
	return fmt.Errorf("complete %d: %w", id, task.ErrNotFound)
}
