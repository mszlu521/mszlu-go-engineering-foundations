package app

import (
	"errors"
	"example.com/taskdesk/store"
	"example.com/taskdesk/task"
	"testing"
)

type failingStore struct{ loadErr, saveErr error }

func (storage failingStore) Load() ([]task.Task, error) { return nil, storage.loadErr }
func (storage failingStore) Save([]task.Task) error     { return storage.saveErr }
func TestAddCompleteAndIdentity(t *testing.T) {
	storage := &store.Memory{}
	first, err := Add(storage, "A", 80)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Add(storage, "B", 80)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != 1 || second.ID != 2 {
		t.Fatal("wrong ids")
	}
	if err := Complete(storage, first.ID); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(Complete(storage, 1), task.ErrAlreadyDone) {
		t.Fatal("duplicate completion accepted")
	}
	if !errors.Is(Complete(storage, 99), task.ErrNotFound) {
		t.Fatal("missing id accepted")
	}
	if !errors.Is(Complete(storage, 0), task.ErrInvalidID) {
		t.Fatal("zero id accepted")
	}
	items, _ := storage.Load()
	if len(items) != 2 || !items[0].Done || items[1].Done || items[0].Title != "A" {
		t.Fatalf("wrong state: %#v", items)
	}
	if _, err := Add(storage, " ", 80); !errors.Is(err, task.ErrEmptyTitle) {
		t.Fatal(err)
	}
	items, _ = storage.Load()
	if len(items) != 2 {
		t.Fatal("invalid add changed state")
	}
}
func TestErrorWrapping(t *testing.T) {
	failure := errors.New("storage unavailable")
	for _, storage := range []failingStore{{loadErr: failure}, {saveErr: failure}} {
		if _, err := Add(storage, "A", 80); !errors.Is(err, failure) {
			t.Fatalf("lost cause: %v", err)
		}
	}
}
