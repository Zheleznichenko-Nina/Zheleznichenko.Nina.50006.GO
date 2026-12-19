package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var (
	errDecorator = errors.New("can't be decorated")
	errNoOutputs = errors.New("separator needs an output")
)

func receive(ctx context.Context, input <-chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case data, ok := <-input:
		return data, ok
	}
}

func send(ctx context.Context, output chan<- string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- data:
		return true
	}
}

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	const prefix = "decorated: "

	for {
		data, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(data, "no decorator") {
			return errDecorator
		}

		if !strings.HasPrefix(data, prefix) {
			data = prefix + data
		}

		if !send(ctx, output, data) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	next := 0

	for {
		data, ok := receive(ctx, input)
		if !ok || !send(ctx, outputs[next], data) {
			return nil
		}

		next = (next + 1) % len(outputs)
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	for _, input := range inputs {
		workers.Add(1)

		go func() {
			defer workers.Done()

			for {
				data, ok := receive(ctx, input)
				if !ok {
					return
				}

				if strings.Contains(data, "no multiplexer") {
					continue
				}

				if !send(ctx, output, data) {
					return
				}
			}
		}()
	}

	workers.Wait()

	return nil
}
