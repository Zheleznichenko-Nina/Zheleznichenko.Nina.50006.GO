package conveyer

import (
	"context"
	"errors"
	"sync"
)

var ErrChanNotFound = errors.New("chan not found")

type runnerFunc func(ctx context.Context) error

type Conveyer struct {
	mu        sync.Mutex
	size      int
	channels  map[string]chan string
	runners   []runnerFunc
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	normalizedSize := size
	if normalizedSize < 0 {
		normalizedSize = 0
	}

	return &Conveyer{
		mu:        sync.Mutex{},
		size:      normalizedSize,
		channels:  make(map[string]chan string),
		runners:   nil,
		closeOnce: sync.Once{},
	}
}

func (c *Conveyer) getOrCreateChan(channelID string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if existingCh, exists := c.channels[channelID]; exists {
		return existingCh
	}

	newCh := make(chan string, c.size)
	c.channels[channelID] = newCh

	return newCh
}

func (c *Conveyer) RegisterDecorator(
	handlerFn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inCh := c.getOrCreateChan(input)
	outCh := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.runners = append(c.runners, func(ctx context.Context) error {
		return handlerFn(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inChs := make([]chan string, len(inputs))
	for i, channelID := range inputs {
		inChs[i] = c.getOrCreateChan(channelID)
	}

	outCh := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.runners = append(c.runners, func(ctx context.Context) error {
		return handlerFn(ctx, inChs, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inCh := c.getOrCreateChan(input)
	outChs := make([]chan string, len(outputs))

	for i, channelID := range outputs {
		outChs[i] = c.getOrCreateChan(channelID)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.runners = append(c.runners, func(ctx context.Context) error {
		return handlerFn(ctx, inCh, outChs)
	})
}

func (c *Conveyer) closeAllChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		for _, targetCh := range c.channels {
			close(targetCh)
		}
	})
}

func (c *Conveyer) awaitRunResult(
	ctx context.Context,
	cancel context.CancelFunc,
	errCh chan error,
	doneCh chan struct{},
) error {
	var runErr error

	select {
	case err := <-errCh:
		runErr = err

		cancel()
		<-doneCh

	case <-ctx.Done():
		cancel()
		<-doneCh

		select {
		case err := <-errCh:
			runErr = err
		default:
			runErr = nil
		}

	case <-doneCh:
		select {
		case err := <-errCh:
			runErr = err
		default:
			runErr = nil
		}
	}

	return runErr
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.Lock()
	runnersCopy := make([]runnerFunc, len(c.runners))
	copy(runnersCopy, c.runners)
	c.mu.Unlock()

	errCh := make(chan error, len(runnersCopy))

	var waitGroup sync.WaitGroup

	for _, runner := range runnersCopy {
		waitGroup.Add(1)

		go func(fn runnerFunc) {
			defer waitGroup.Done()

			err := fn(runCtx)
			if err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(runner)
	}

	doneCh := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(doneCh)
	}()

	runErr := c.awaitRunResult(ctx, cancel, errCh, doneCh)
	c.closeAllChannels()

	return runErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()
	targetCh, exists := c.channels[input]
	c.mu.Unlock()

	if !exists {
		return ErrChanNotFound
	}

	targetCh <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	targetCh, exists := c.channels[output]
	c.mu.Unlock()

	if !exists {
		return "", ErrChanNotFound
	}

	val, ok := <-targetCh
	if !ok {
		return "undefined", nil
	}

	return val, nil
}
