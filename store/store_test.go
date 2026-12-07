package store

import (
	"errors"
	"example.com/taskdesk/task"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestFileSaveReloadAndRejectCorruption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	file := &File{Path: path}
	missing, err := file.Load()
	if err != nil || len(missing) != 0 {
		t.Fatal("missing file not empty")
	}
	want := []task.Task{{ID: 1, Title: "复习网络"}}
	if err := file.Save(want); err != nil {
		t.Fatal(err)
	}
	loaded, err := (&File{Path: path}).Load()
	if err != nil || !reflect.DeepEqual(loaded, want) {
		t.Fatalf("reload=%#v %v", loaded, err)
	}
	want[0].Done = true
	if err := file.Save(want); err != nil {
		t.Fatal(err)
	}
	loaded, err = file.Load()
	if err != nil || !loaded[0].Done {
		t.Fatal("replacement lost state")
	}
	corruptions := []string{
		`{`, `null`, `{"version":2,"tasks":[]}`, `{"version":1,"tasks":null}`,
		`{"version":1,"tasks":[],"unknown":true}`, `{"version":1,"tasks":[]} {}`,
		`{"version":1,"tasks":[{"id":1,"title":"Go","done":false,"extra":1}]}`,
		`{"version":1,"tasks":[{"id":1,"title":"Go","done":false},{"id":1,"title":"Java","done":false}]}`,
		string([]byte{0xff}),
	}
	for _, content := range corruptions {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := file.Load(); err == nil {
			t.Fatalf("accepted %q", content)
		}
		data, _ := os.ReadFile(path)
		if string(data) != content {
			t.Fatal("load rewrote bad input")
		}
	}
	if err := os.WriteFile(path, []byte(strings.Repeat("x", MaxFileBytes+1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Load(); !errors.Is(err, ErrFileTooLarge) {
		t.Fatal(err)
	}
}
func TestSaveValidationAndRenameFailurePreserveTarget(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "tasks.json")
	file := &File{Path: path}
	if err := file.Save([]task.Task{{ID: 1, Title: "Go"}}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	if err := file.Save([]task.Task{{ID: 0, Title: "bad"}}); err == nil {
		t.Fatal("invalid save accepted")
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("invalid save changed target")
	}
	blocked := filepath.Join(directory, "blocked")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	if err := (&File{Path: blocked}).Save([]task.Task{{ID: 1, Title: "Go"}}); err == nil {
		t.Fatal("directory replacement accepted")
	}
	found, _ := filepath.Glob(filepath.Join(directory, ".taskdesk-*.tmp"))
	if len(found) != 0 {
		t.Fatal("temporary files remain")
	}
}
func TestMemoryDoesNotShareReturnedSlice(t *testing.T) {
	storage := &Memory{}
	original := []task.Task{{ID: 1, Title: "Go"}}
	if err := storage.Save(original); err != nil {
		t.Fatal(err)
	}
	original[0].Done = true
	loaded, _ := storage.Load()
	if loaded[0].Done {
		t.Fatal("Save retained caller slice")
	}
	loaded[0].Done = true
	again, _ := storage.Load()
	if again[0].Done {
		t.Fatal("Load exposed stored slice")
	}
}
