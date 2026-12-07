package config

import (
	"fmt"
	"strconv"
	"time"
)

type Config struct {
	FilePath string
	MaxTitle int
	Timeout  time.Duration
}

func Load(getenv func(string) string) (Config, error) {
	cfg := Config{FilePath: "taskdesk.json", MaxTitle: 80, Timeout: 2 * time.Second}
	if value := getenv("TASK_FILE"); value != "" {
		cfg.FilePath = value
	}
	if value := getenv("TASK_MAX_TITLE"); value != "" {
		number, err := strconv.Atoi(value)
		if err != nil || number < 1 || number > 80 {
			return Config{}, fmt.Errorf("TASK_MAX_TITLE must be between 1 and 80")
		}
		cfg.MaxTitle = number
	}
	if value := getenv("TASK_TIMEOUT"); value != "" {
		duration, err := time.ParseDuration(value)
		if err != nil || duration <= 0 || duration > time.Minute {
			return Config{}, fmt.Errorf("TASK_TIMEOUT must be greater than zero and at most 1m")
		}
		cfg.Timeout = duration
	}
	return cfg, nil
}
