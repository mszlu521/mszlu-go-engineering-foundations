package task

import (
	"errors"
	"testing"
)

func TestNewAndComplete(t *testing.T) {
	cases := []struct {
		title string
		max   int
		want  error
	}{
		{" 复习网络 ", 80, nil}, {" ", 80, ErrEmptyTitle},
		{"中😀", 1, ErrInvalidTitle}, {"line\nbreak", 80, ErrInvalidTitle},
		{string([]byte{0xff}), 80, ErrInvalidTitle}, {"Go", 0, ErrInvalidTitle},
	}
	for _, tt := range cases {
		item, err := New(tt.title, tt.max)
		if !errors.Is(err, tt.want) {
			t.Fatalf("title=%q got %v want %v", tt.title, err, tt.want)
		}
		if err != nil {
			continue
		}
		if err := item.Complete(); err != nil || !item.Done {
			t.Fatal("first completion failed")
		}
		if !errors.Is(item.Complete(), ErrAlreadyDone) {
			t.Fatal("second completion accepted")
		}
	}
}
func TestSnapshotValidation(t *testing.T) {
	cases := [][]Task{
		{{ID: 0, Title: "Go"}}, {{ID: MaxID + 1, Title: "Go"}},
		{{ID: 1, Title: " A "}}, {{ID: 1, Title: "A"}, {ID: 1, Title: "B"}},
	}
	for _, items := range cases {
		if !errors.Is(Validate(items), ErrInvalidSnapshot) {
			t.Fatal("invalid snapshot accepted")
		}
	}
}
