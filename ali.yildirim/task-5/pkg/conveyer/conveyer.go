package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefinedValue = "undefined"

var (
	ErrChanNotFound    = errors.New("chan not found")
	ErrConveyerStopped = errors.New("conveyer stopped")
)

type Conveyer struct {
	size     int
	mutex    sync.RWMutex
	channels map[string]chan string
	tasks    []func(ctx context.Context) error
	done     chan struct{}
	senders  sync.WaitGroup
	closed   bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     max(size, 0),
		mutex:    sync.RWMutex{},
		channels: make(map[string]chan string),
		tasks:    nil,
		done:     make(chan struct{}),
		senders:  sync.WaitGroup{},
		closed:   false,
	}
}

func (c *Conveyer) channel(name string) chan string {
	existing, found := c.channels[name]
	if found {
		return existing
	}

	created := make(chan string, c.size)
	c.channels[name] = created

	return created
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input, output chan string) error,
	input, output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	inputChan := c.channel(input)
	outputChan := c.channel(output)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	inputChans := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inputChans = append(inputChans, c.channel(name))
	}

	outputChan := c.channel(output)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	inputChan := c.channel(input)

	outputChans := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outputChans = append(outputChans, c.channel(name))
	}

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mutex.RLock()
	tasks := make([]func(ctx context.Context) error, len(c.tasks))
	copy(tasks, c.tasks)
	c.mutex.RUnlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		firstErr  error
	)

	for _, task := range tasks {
		waitGroup.Add(1)

		go func(run func(ctx context.Context) error) {
			defer waitGroup.Done()

			if err := run(runCtx); err != nil {
				errOnce.Do(func() {
					firstErr = err
				})

				cancel()
			}
		}(task)
	}

	waitGroup.Wait()

	c.shutdown()

	return firstErr
}

func (c *Conveyer) shutdown() {
	c.mutex.Lock()

	if c.closed {
		c.mutex.Unlock()

		return
	}

	c.closed = true

	close(c.done)
	c.mutex.Unlock()

	c.senders.Wait()

	c.mutex.Lock()
	defer c.mutex.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}

func (c *Conveyer) Send(input, data string) error {
	c.mutex.RLock()

	channel, found := c.channels[input]
	if !found {
		c.mutex.RUnlock()

		return ErrChanNotFound
	}

	if c.closed {
		c.mutex.RUnlock()

		return ErrConveyerStopped
	}

	c.senders.Add(1)
	c.mutex.RUnlock()

	defer c.senders.Done()

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return ErrConveyerStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mutex.RLock()
	channel, found := c.channels[output]
	c.mutex.RUnlock()

	if !found {
		return "", ErrChanNotFound
	}

	data, ok := <-channel
	if !ok {
		return undefinedValue, nil
	}

	return data, nil
}
