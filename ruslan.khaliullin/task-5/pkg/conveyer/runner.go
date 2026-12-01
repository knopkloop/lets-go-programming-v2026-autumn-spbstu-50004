package conveyer

import (
	"context"
	"fmt"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer c.closeAllChannels()

	c.mu.RLock()
	tasks := make([]handlerTask, len(c.tasks))
	copy(tasks, c.tasks)
	c.mu.RUnlock()

	var (
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)

	for _, task := range tasks {
		wg.Add(1)

		go func(t handlerTask) {
			defer wg.Done()

			if err := t(runCtx); err != nil {
				errOnce.Do(func() {
					firstErr = fmt.Errorf("handler execution failed: %w", err)
					cancel()
				})
			}
		}(task)
	}

	wg.Wait()

	return firstErr
}
