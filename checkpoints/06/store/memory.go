package store

import "example.com/taskdesk/task"

type Memory struct{ items []task.Task }

func (memory *Memory) Load() ([]task.Task, error) {
	return append([]task.Task(nil), memory.items...), nil
}
func (memory *Memory) Save(items []task.Task) error {
	memory.items = append([]task.Task(nil), items...)
	return nil
}

var _ task.Storage = (*Memory)(nil)
