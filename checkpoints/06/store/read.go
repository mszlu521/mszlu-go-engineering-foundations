package store

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const MaxFileBytes = 1_048_576

var ErrFileTooLarge = errors.New("task file exceeds 1 MiB")

func ReadData(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open task file: %w", err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxFileBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read task file: %w", err)
	}
	if len(data) > MaxFileBytes {
		return nil, ErrFileTooLarge
	}
	return data, nil
}
