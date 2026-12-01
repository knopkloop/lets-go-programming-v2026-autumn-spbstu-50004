package conveyer

import (
	"context"
	"errors"
	"sync"
)

const (
	undefinedValue = "undefined"
	minChanSize    = 0
)

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrConveyerClosed = errors.New("conveyer is closed")
)

type handlerTask func(ctx context.Context) error

type Conveyer struct {
	size      int
	mu        sync.RWMutex
	channels  map[string]chan string
	tasks     []handlerTask
	closed    bool
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	if size < minChanSize {
		size = minChanSize
	}

	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		tasks:    make([]handlerTask, 0),
	}
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	ch, exists := c.channels[name]
	if !exists {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}

func (c *Conveyer) getChan(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	ch, exists := c.channels[name]

	return ch, exists
}

func (c *Conveyer) closeAllChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		c.closed = true

		for _, ch := range c.channels {
			close(ch)
		}
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()

	if c.closed {
		c.mu.RUnlock()

		return ErrConveyerClosed
	}

	ch, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return ErrChanNotFound
	}

	ch <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, exists := c.getChan(output)
	if !exists {
		return "", ErrChanNotFound
	}

	val, ok := <-ch
	if !ok {
		return undefinedValue, nil
	}

	return val, nil
}
