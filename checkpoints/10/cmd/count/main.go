package main

import (
	"example.com/taskdesk/stats"
	"fmt"
	"os"
)

func main() {
	total, err := stats.Count(4, 1000)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("completed:", total)
}
