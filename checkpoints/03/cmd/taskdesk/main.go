package main

import (
	"example.com/taskdesk/store"
	"example.com/taskdesk/task"
	"fmt"
	"os"
)

func run() error {
	var storage task.Storage = &store.Memory{}
	if err := storage.Save([]task.Task{{ID: 1, Title: "复习网络"}}); err != nil {
		return err
	}
	items, err := storage.Load()
	if err != nil {
		return err
	}
	items[0].Complete()
	beforeSave, err := storage.Load()
	if err != nil {
		return err
	}
	fmt.Println("before Save:", beforeSave[0].Done)
	if err := storage.Save(items); err != nil {
		return err
	}
	afterSave, err := storage.Load()
	if err != nil {
		return err
	}
	fmt.Println("after Save:", afterSave[0].Done)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
