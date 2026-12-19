package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/aliyildirim/task-5/pkg/conveyer"
	"github.com/aliyildirim/task-5/pkg/handlers"
)

const channelSize = 10

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pipeline := conveyer.New(channelSize)

	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"first", "second"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"first", "second"}, "output")

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- pipeline.Run(runCtx)
	}()

	for _, line := range []string{"hello", "no multiplexer here", "world"} {
		if err := pipeline.Send("input", line); err != nil {
			panic(err)
		}
	}

	for range 2 {
		value, err := pipeline.Recv("output")
		if err != nil {
			panic(err)
		}

		log.Println(value)
	}

	cancel()

	if err := <-done; err != nil {
		panic(err)
	}
}
