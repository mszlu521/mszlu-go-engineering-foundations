package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"example.com/taskdesk/task"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"
)

type File struct{ Path string }
type snapshot struct {
	Version int         `json:"version"`
	Tasks   []task.Task `json:"tasks"`
}

func (file *File) Load() ([]task.Task, error) {
	data, err := ReadData(file.Path)
	if errors.Is(err, os.ErrNotExist) {
		return []task.Task{}, nil
	}
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("task file must use UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var saved snapshot
	if err := decoder.Decode(&saved); err != nil {
		return nil, fmt.Errorf("decode tasks: %w", err)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("task file must contain one JSON value")
	}
	if saved.Version != 1 || saved.Tasks == nil {
		return nil, fmt.Errorf("task file requires version 1 and a tasks array")
	}
	if err := task.Validate(saved.Tasks); err != nil {
		return nil, err
	}
	return saved.Tasks, nil
}
func (file *File) Save(items []task.Task) error {
	if err := task.Validate(items); err != nil {
		return err
	}
	if items == nil {
		items = []task.Task{}
	}
	data, err := json.MarshalIndent(snapshot{Version: 1, Tasks: items}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode tasks: %w", err)
	}
	data = append(data, '\n')
	if len(data) > MaxFileBytes {
		return ErrFileTooLarge
	}
	temporary, err := os.CreateTemp(filepath.Dir(file.Path), ".taskdesk-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary task file: %w", err)
	}
	name := temporary.Name()
	defer os.Remove(name)
	defer temporary.Close()
	if err := temporary.Chmod(0o600); err != nil {
		return fmt.Errorf("set task file permissions: %w", err)
	}
	written, err := temporary.Write(data)
	if err != nil {
		return fmt.Errorf("write tasks: %w", err)
	}
	if written != len(data) {
		return io.ErrShortWrite
	}
	if err := temporary.Sync(); err != nil {
		return fmt.Errorf("sync tasks: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close tasks: %w", err)
	}
	if err := os.Rename(name, file.Path); err != nil {
		return fmt.Errorf("replace tasks: %w", err)
	}
	return nil
}

var _ task.Storage = (*File)(nil)
