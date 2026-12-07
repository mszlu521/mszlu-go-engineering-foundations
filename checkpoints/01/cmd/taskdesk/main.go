package main

import (
	"example.com/taskdesk/task"
	"fmt"
)

func main() {
	item := task.Task{ID: 1, Title: "复习网络"}
	fmt.Println(item.ID, item.Title, item.Done)
}
