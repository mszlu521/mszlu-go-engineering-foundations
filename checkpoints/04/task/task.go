package task

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxID = 1_000_000_000

var (
	ErrEmptyTitle      = errors.New("title is empty")
	ErrInvalidTitle    = errors.New("title is invalid")
	ErrInvalidID       = errors.New("task id must be positive")
	ErrNotFound        = errors.New("task not found")
	ErrAlreadyDone     = errors.New("task is already completed")
	ErrInvalidSnapshot = errors.New("invalid task snapshot")
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func New(title string, maximum int) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, ErrEmptyTitle
	}
	if maximum < 1 || maximum > 80 || !utf8.ValidString(title) || utf8.RuneCountInString(title) > maximum {
		return Task{}, ErrInvalidTitle
	}
	for _, point := range title {
		if unicode.IsControl(point) {
			return Task{}, ErrInvalidTitle
		}
	}
	return Task{Title: title}, nil
}
func (item *Task) Complete() error {
	if item.Done {
		return ErrAlreadyDone
	}
	item.Done = true
	return nil
}
func Validate(items []Task) error {
	seen := make(map[int]bool)
	for _, item := range items {
		normalized, err := New(item.Title, 80)
		if item.ID < 1 || item.ID > MaxID || seen[item.ID] || err != nil || normalized.Title != item.Title {
			return fmt.Errorf("%w: id=%d", ErrInvalidSnapshot, item.ID)
		}
		seen[item.ID] = true
	}
	return nil
}
