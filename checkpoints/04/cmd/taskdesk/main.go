package main

import (
	"errors"
	"example.com/taskdesk/app"
	"example.com/taskdesk/store"
	"example.com/taskdesk/task"
	"fmt"
	"os"
)

func run() error {
	storage := &store.Memory{}
	created, err := app.Add(storage, "复习网络", 80)
	if err != nil {
		return err
	}
	if err := app.Complete(storage, created.ID); err != nil {
		return err
	}
	err = app.Complete(storage, created.ID)
	fmt.Println("error:", err)
	fmt.Println("already_done:", errors.Is(err, task.ErrAlreadyDone))
	fmt.Println("same_text_is_same_error:", errors.Is(errors.New("task is already completed"), task.ErrAlreadyDone))
	items, err := storage.Load()
	if err != nil {
		return err
	}
	fmt.Println("count:", len(items), "done:", items[0].Done)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
