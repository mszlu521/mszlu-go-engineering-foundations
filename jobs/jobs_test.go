package jobs

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCancellationBeforeAndBetweenSteps(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	completed := 0
	err := Run(ctx, 3, 0, func(int) { completed++ })
	if !errors.Is(err, context.Canceled) || completed != 0 {
		t.Fatal(completed, err)
	}
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	err = Run(ctx, 3, 0, func(int) { completed++; cancel() })
	if !errors.Is(err, context.Canceled) || completed != 1 {
		t.Fatal(completed, err)
	}
}
func TestDeadlineAndSuccess(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	if err := Run(ctx, 3, 0, func(int) { t.Fatal("expired context ran callback") }); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	completed := 0
	if err := Run(context.Background(), 3, 0, func(int) { completed++ }); err != nil || completed != 3 {
		t.Fatal(completed, err)
	}
	if err := Run(context.Background(), -1, 0, func(int) {}); err == nil {
		t.Fatal("negative count accepted")
	}
}
