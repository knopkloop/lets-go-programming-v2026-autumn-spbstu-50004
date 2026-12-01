package main

import (
	"context"
	"errors"
	"log"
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
				log.Println("decoration error:", err)

				return
			}

			log.Println("conveyer stopped:", err)
		}
	}()

	if err := conv.Send("input", "hello world"); err != nil {
		if errors.Is(err, conveyer.ErrChanNotFound) {
			log.Println("channel error:", err)
		}

		return
	}

	result, err := conv.Recv("result")
	if err != nil {
		log.Println("receive error:", err)

		return
	}

	log.Println("result:", result)
}
