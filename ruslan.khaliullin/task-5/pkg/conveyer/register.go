package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	fn func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChan(input)
	outCh := c.getOrCreateChan(output)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(
		ctx context.Context,
		inputs []chan string,
		output chan string,
	) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChans := make([]chan string, len(inputs))
	for i, name := range inputs {
		inChans[i] = c.getOrCreateChan(name)
	}

	outCh := c.getOrCreateChan(output)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return fn(ctx, inChans, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(
		ctx context.Context,
		input chan string,
		outputs []chan string,
	) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChan(input)

	outChans := make([]chan string, len(outputs))
	for i, name := range outputs {
		outChans[i] = c.getOrCreateChan(name)
	}

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return fn(ctx, inCh, outChans)
	})
}
