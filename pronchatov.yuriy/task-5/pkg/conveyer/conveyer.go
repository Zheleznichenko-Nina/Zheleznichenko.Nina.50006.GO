package conveyer

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

const Undefined = "undefined"

var (
	errNotFound = errors.New("chan not found")
	errStopped  = errors.New("conveyer stopped")
	errStarted  = errors.New("conveyer already started")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error

	started atomic.Bool
	done    chan struct{}
	sendMu  sync.RWMutex
	closed  bool
}

func New(size int) *Conveyer {
	pipeline := new(Conveyer)
	pipeline.size = size
	pipeline.channels = make(map[string]chan string)
	pipeline.done = make(chan struct{})

	return pipeline
}

func (c *Conveyer) channel(name string) chan string {
	if c.channels[name] == nil {
		c.channels[name] = make(chan string, c.size)
	}

	return c.channels[name]
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	in, out := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	in, out := c.channelList(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	in, out := c.channel(input), c.channelList(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return errStarted
	}

	ctx, cancel := context.WithCancel(ctx)
	errs := make(chan error, len(c.handlers))

	var workers sync.WaitGroup

	for _, handler := range c.handlers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := handler(ctx); err != nil {
				errs <- err
			}
		}()
	}

	var err error

	select {
	case <-ctx.Done():
	case err = <-errs:
	}

	cancel()
	close(c.done)
	workers.Wait()

	c.sendMu.Lock()
	c.closed = true

	for _, ch := range c.channels {
		close(ch)
	}

	c.sendMu.Unlock()

	return err
}

func (c *Conveyer) Send(input, data string) error {
	channel, ok := c.channels[input]
	if !ok {
		return errNotFound
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	if c.closed {
		return errStopped
	}

	select {
	case <-c.done:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, ok := c.channels[output]
	if !ok {
		return "", errNotFound
	}

	data, open := <-ch
	if !open {
		return Undefined, nil
	}

	return data, nil
}
