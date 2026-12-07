package config

import (
	"testing"
	"time"
)

func TestConfig(t *testing.T) {
	cfg, err := Load(func(string) string { return "" })
	if err != nil || cfg.MaxTitle != 80 || cfg.Timeout != 2*time.Second || cfg.FilePath != "taskdesk.json" {
		t.Fatal(cfg, err)
	}
	values := map[string]string{"TASK_FILE": "custom.json", "TASK_MAX_TITLE": "4", "TASK_TIMEOUT": "75ms"}
	cfg, err = Load(func(name string) string { return values[name] })
	if err != nil || cfg.MaxTitle != 4 || cfg.Timeout != 75*time.Millisecond || cfg.FilePath != "custom.json" {
		t.Fatal(cfg, err)
	}
	for name, bad := range map[string][]string{"TASK_MAX_TITLE": {"0", "81", "oops"}, "TASK_TIMEOUT": {"0s", "-1s", "61s", "oops"}} {
		for _, value := range bad {
			if _, err := Load(func(key string) string {
				if key == name {
					return value
				}
				return ""
			}); err == nil {
				t.Fatal(name, value)
			}
		}
	}
}
