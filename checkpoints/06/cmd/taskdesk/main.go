package main

import (
	"example.com/taskdesk/app"
	"example.com/taskdesk/store"
	"fmt"
	"os"
	"strconv"
)

func run() error {
	storage := &store.File{Path: "taskdesk.json"}
	args := os.Args[1:]
	if len(args) == 0 {
		return fmt.Errorf("usage: taskdesk add TITLE | list | complete ID")
	}
	switch args[0] {
	case "add":
		if len(args) != 2 {
			return fmt.Errorf("add requires one quoted title")
		}
		item, err := app.Add(storage, args[1], 80)
		if err != nil {
			return err
		}
		fmt.Println("ADDED", item.ID)
	case "list":
		if len(args) != 1 {
			return fmt.Errorf("list takes no arguments")
		}
		items, err := storage.Load()
		if err != nil {
			return err
		}
		for _, item := range items {
			fmt.Printf("%d %t %s\n", item.ID, item.Done, item.Title)
		}
	case "complete":
		if len(args) != 2 {
			return fmt.Errorf("complete requires one id")
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid task id: %w", err)
		}
		if err := app.Complete(storage, id); err != nil {
			return err
		}
		fmt.Println("COMPLETED", id)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
