package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const decoratorPrefix = "decorated: "

var (
	ErrCantBeDecorated = errors.New("can't be decorated")
	ErrContextCanceled = errors.New("context canceled")
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("%w: %w", ErrContextCanceled, ctx.Err())

		case msg, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(msg, "no decorator") {
				return ErrCantBeDecorated
			}

			res := msg
			if !strings.HasPrefix(msg, decoratorPrefix) {
				res = decoratorPrefix + msg
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("%w: %w", ErrContextCanceled, ctx.Err())

			case output <- res:
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	errCh := make(chan error, len(inputs))

	for _, inputCh := range inputs {
		waitGroup.Add(1)

		go func(workerCh chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					errCh <- fmt.Errorf("%w: %w", ErrContextCanceled, ctx.Err())

					return

				case msg, ok := <-workerCh:
					if !ok {
						return
					}

					if strings.Contains(msg, "no multiplexer") {
						continue
					}

					select {
					case <-ctx.Done():
						errCh <- fmt.Errorf("%w: %w", ErrContextCanceled, ctx.Err())

						return

					case output <- msg:
					}
				}
			}
		}(inputCh)
	}

	doneCh := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(doneCh)
	}()

	select {
	case err := <-errCh:
		return err

	case <-doneCh:
		return nil

	case <-ctx.Done():
		return fmt.Errorf("%w: %w", ErrContextCanceled, ctx.Err())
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
			return fmt.Errorf("%w: %w", ErrContextCanceled, ctx.Err())

		case msg, ok := <-input:
			if !ok {
				return nil
			}

			outCh := outputs[idx%len(outputs)]
			idx++

			select {
			case <-ctx.Done():
				return fmt.Errorf("%w: %w", ErrContextCanceled, ctx.Err())

			case outCh <- msg:
			}
		}
	}
}
