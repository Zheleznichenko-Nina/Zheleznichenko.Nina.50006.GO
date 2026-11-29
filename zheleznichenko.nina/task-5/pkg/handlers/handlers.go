package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const decoratorPrefix = "decorated: "

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-input:
			if !ok {
				return nil
			}
			if strings.Contains(msg, "no decorator") {
				return errors.New("can't be decorated")
			}
			res := msg
			if !strings.HasPrefix(msg, decoratorPrefix) {
				res = decoratorPrefix + msg
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case output <- res:
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var wg sync.WaitGroup
	errCh := make(chan error, len(inputs))

	for _, in := range inputs {
		wg.Add(1)
		go func(ch chan string) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					errCh <- ctx.Err()
					return
				case msg, ok := <-ch:
					if !ok {
						return
					}
					if strings.Contains(msg, "no multiplexer") {
						continue
					}
					select {
					case <-ctx.Done():
						errCh <- ctx.Err()
						return
					case output <- msg:
					}
				}
			}
		}(in)
	}

	doneCh := make(chan struct{})
	go func() {
		wg.Wait()
		close(doneCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-doneCh:
		return nil
	case <-ctx.Done():
		return ctx.Err()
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
			return ctx.Err()
		case msg, ok := <-input:
			if !ok {
				return nil
			}
			out := outputs[idx%len(outputs)]
			idx++
			select {
			case <-ctx.Done():
				return ctx.Err()
			case out <- msg:
			}
		}
	}
}
