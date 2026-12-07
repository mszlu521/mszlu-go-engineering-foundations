package stats

import (
	"fmt"
	"sync"
)

func Count(workers, perWorker int) (int, error) {
	if workers < 1 || workers > 16 || perWorker < 0 || perWorker > 10000 {
		return 0, fmt.Errorf("unsupported worker count or workload")
	}
	var mu sync.Mutex
	var group sync.WaitGroup
	total := 0
	group.Add(workers)
	for index := 0; index < workers; index++ {
		go func() {
			defer group.Done()
			for item := 0; item < perWorker; item++ {
				mu.Lock()
				total++
				mu.Unlock()
			}
		}()
	}
	group.Wait()
	return total, nil
}
