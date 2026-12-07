package main

import (
	"example.com/taskdesk/store"
	"fmt"
	"os"
)

func run() error {
	data, err := store.ReadData("sample.txt")
	if err != nil {
		return err
	}
	fmt.Printf("bytes=%d text=%q\n", len(data), string(data))
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
