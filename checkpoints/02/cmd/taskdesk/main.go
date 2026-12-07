package main

import (
	"example.com/taskdesk/task"
	"fmt"
)

func main() {
	item := task.Task{ID: 1, Title: "复习网络"}
	copied := item
	copied.Complete()
	fmt.Println("after copy:", item.Done, copied.Done)
	pointer := &item
	pointer.Complete()
	fmt.Println("after pointer:", item.Done, copied.Done)
}
