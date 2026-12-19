package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const (
	decoratorPrefix       = "decorated: "
	skipDecoratorMarker   = "no decorator"
	skipMultiplexerMarker = "no multiplexer"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil

		case msg, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(msg, skipDecoratorMarker) {
				return fmt.Errorf("%w", ErrCantBeDecorated)
			}

			res := msg
			if !strings.HasPrefix(msg, decoratorPrefix) {
				res = decoratorPrefix + msg
			}

			select {
			case <-ctx.Done():
				return nil

			case output <- res:
			}
		}
	}
}

func forwardChannel(ctx context.Context, inputCh chan string, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return

		case msg, ok := <-inputCh:
			if !ok {
				return
			}

			if strings.Contains(msg, skipMultiplexerMarker) {
				continue
			}

			select {
			case <-ctx.Done():
				return

			case output <- msg:
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return nil
	}

	var waitGroup sync.WaitGroup

	for _, inputCh := range inputs {
		waitGroup.Add(1)

		go func(workerCh chan string) {
			defer waitGroup.Done()

			forwardChannel(ctx, workerCh, output)
		}(inputCh)
	}

	doneCh := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(doneCh)
	}()

	select {
	case <-doneCh:
		return nil

	case <-ctx.Done():
		return nil
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	idx := 0

	for {
		select {
		case <-ctx.Done():
			return nil

		case msg, ok := <-input:
			if !ok {
				return nil
			}

			outCh := outputs[idx%len(outputs)]
			idx++

			select {
			case <-ctx.Done():
				return nil

			case outCh <- msg:
			}
		}
	}
}
