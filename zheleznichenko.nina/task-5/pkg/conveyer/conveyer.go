package conveyer

import (
	"context"
	"errors"
	"sync"
)

type runnerFunc func(ctx context.Context) error

type Conveyer struct {
	mu        sync.Mutex
	size      int
	channels  map[string]chan string
	runners   []runnerFunc
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) getOrCreateChan(id string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ch, exists := c.channels[id]; exists {
		return ch
	}
	ch := make(chan string, c.size)
	c.channels[id] = ch
	return ch
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inCh := c.getOrCreateChan(input)
	outCh := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()
	c.runners = append(c.runners, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inChs := make([]chan string, len(inputs))
	for i, id := range inputs {
		inChs[i] = c.getOrCreateChan(id)
	}
	outCh := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()
	c.runners = append(c.runners, func(ctx context.Context) error {
		return fn(ctx, inChs, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inCh := c.getOrCreateChan(input)
	outChs := make([]chan string, len(outputs))
	for i, id := range outputs {
		outChs[i] = c.getOrCreateChan(id)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.runners = append(c.runners, func(ctx context.Context) error {
		return fn(ctx, inCh, outChs)
	})
}

func (c *Conveyer) closeAllChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		for _, ch := range c.channels {
			close(ch)
		}
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.Lock()
	runnersCopy := make([]runnerFunc, len(c.runners))
	copy(runnersCopy, c.runners)
	c.mu.Unlock()

	errCh := make(chan error, len(runnersCopy))
	var wg sync.WaitGroup

	for _, r := range runnersCopy {
		wg.Add(1)
		go func(fn runnerFunc) {
			defer wg.Done()
			if err := fn(runCtx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(r)
	}

	doneCh := make(chan struct{})
	go func() {
		wg.Wait()
		close(doneCh)
	}()

	var runErr error
	select {
	case err := <-errCh:
		runErr = err
		cancel()
		<-doneCh
	case <-ctx.Done():
		runErr = ctx.Err()
		cancel()
		<-doneCh
	case <-doneCh:
	}

	c.closeAllChannels()
	return runErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()
	ch, exists := c.channels[input]
	c.mu.Unlock()

	if !exists {
		return errors.New("chan not found")
	}

	ch <- data
	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	ch, exists := c.channels[output]
	c.mu.Unlock()

	if !exists {
		return "", errors.New("chan not found")
	}

	val, ok := <-ch
	if !ok {
		return "undefined", nil
	}
	return val, nil
}
