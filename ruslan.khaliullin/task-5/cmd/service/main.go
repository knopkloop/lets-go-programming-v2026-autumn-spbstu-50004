package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/knopkloop/task-5/pkg/conveyer"
	"github.com/knopkloop/task-5/pkg/handlers"
)

const (
	defaultChanSize = 10
	runTimeout      = 2 * time.Second
)

func main() {
	conv := conveyer.New(defaultChanSize)

	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	conv.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"out1", "out2"})
	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"out1", "out2"}, "result")

	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()

	go func() {
		if err := conv.Run(ctx); err != nil {
			if errors.Is(err, handlers.ErrCantBeDecorated) {
				fmt.Println("decoration error:", err)

				return
			}

			fmt.Println("conveyer stopped:", err)
		}
	}()

	if err := conv.Send("input", "hello world"); err != nil {
		if errors.Is(err, conveyer.ErrChanNotFound) {
			fmt.Println("channel error:", err)
		}

		return
	}

	result, err := conv.Recv("result")
	if err != nil {
		fmt.Println("receive error:", err)

		return
	}

	fmt.Println("result:", result)
}
