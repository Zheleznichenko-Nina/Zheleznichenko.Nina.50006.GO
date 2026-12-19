package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratedPrefix     = "decorated: "
	noDecoratorMarker   = "no decorator"
	noMultiplexerMarker = "no multiplexer"
)

var (
	ErrCantBeDecorated = errors.New("can't be decorated")
	ErrNoOutputs       = errors.New("separator has no output channels")
	ErrNoInputs        = errors.New("multiplexer has no input channels")
)

func PrefixDecoratorFunc(
	ctx context.Context,
	input, output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case item, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(item, noDecoratorMarker) {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(item, decoratedPrefix) {
				item = decoratedPrefix + item
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- item:
			}
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	counter := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case item, ok := <-input:
			if !ok {
				return nil
			}

			target := outputs[counter%len(outputs)]
			counter++

			select {
			case <-ctx.Done():
				return nil
			case target <- item:
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	if len(inputs) == 0 {
		return ErrNoInputs
	}

	var waitGroup sync.WaitGroup

	for _, input := range inputs {
		waitGroup.Add(1)

		go func(source chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case item, ok := <-source:
					if !ok {
						return
					}

					if strings.Contains(item, noMultiplexerMarker) {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- item:
					}
				}
			}
		}(input)
	}

	waitGroup.Wait()

	return nil
}
