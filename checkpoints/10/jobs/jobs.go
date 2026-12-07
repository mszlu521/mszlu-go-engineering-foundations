package jobs

import (
	"context"
	"fmt"
	"time"
)

func wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
func Run(ctx context.Context, count int, delay time.Duration, onDone func(int)) error {
	if count < 0 || count > 100 || delay < 0 || onDone == nil {
		return fmt.Errorf("invalid job parameters")
	}
	for index := 1; index <= count; index++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := wait(ctx, delay); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		onDone(index)
	}
	return nil
}
