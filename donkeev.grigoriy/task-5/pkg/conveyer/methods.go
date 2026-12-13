package conveyer

import (
	"context"
	"errors"
	"sync"
)

func (c *conveyerStruct) getOrCreateChan(name string) chan string {
	if ch, ok := c.channels[name]; ok {
		return ch
	}
	ch := make(chan string, c.size)
	c.channels[name] = ch
	return ch
}

func (c *conveyerStruct) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.getOrCreateChan(input)
	c.getOrCreateChan(output)

	c.handlers = append(c.handlers, handlerInfo{
		fn:      fn,
		inputs:  []string{input},
		outputs: []string{output},
	})
}

func (c *conveyerStruct) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	for _, in := range inputs {
		c.getOrCreateChan(in)
	}
	c.getOrCreateChan(output)

	c.handlers = append(c.handlers, handlerInfo{
		fn:      fn,
		inputs:  inputs,
		outputs: []string{output},
	})
}

func (c *conveyerStruct) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.getOrCreateChan(input)
	for _, out := range outputs {
		c.getOrCreateChan(out)
	}

	c.handlers = append(c.handlers, handlerInfo{
		fn:      fn,
		inputs:  []string{input},
		outputs: outputs,
	})
}

func (c *conveyerStruct) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(c.handlers))
	var wg sync.WaitGroup

	for _, h := range c.handlers {
		wg.Add(1)
		go func(info handlerInfo) {
			defer wg.Done()

			inChans := make([]chan string, len(info.inputs))
			for i, name := range info.inputs {
				inChans[i] = c.channels[name]
			}
			outChans := make([]chan string, len(info.outputs))
			for i, name := range info.outputs {
				outChans[i] = c.channels[name]
			}

			var err error
			switch info.typ {
			case decoratorType:
				fn := info.fn.(func(context.Context, chan string, chan string) error)
				err = fn(runCtx, inChans[0], outChans[0])
			case multiplexerType:
				fn := info.fn.(func(context.Context, []chan string, chan string) error)
				err = fn(runCtx, inChans, outChans[0])
			case separatorType:
				fn := info.fn.(func(context.Context, chan string, []chan string) error)
				err = fn(runCtx, inChans[0], outChans)
			}

			if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				errCh <- err
			}
		}(h)
	}

	go func() {
		wg.Wait()
		close(errCh)
		for _, ch := range c.channels {
			close(ch)
		}
	}()

	select {
	case <-ctx.Done():
		cancel()
		<-errCh
		return ctx.Err()
	case err := <-errCh:
		if err != nil {
			cancel()
			<-errCh
			return err
		}
		return nil
	}
}

func (c *conveyerStruct) Send(input string, data string) error {
	ch, ok := c.channels[input]
	if !ok {
		return errors.New("chan not found")
	}
	ch <- data
	return nil
}

func (c *conveyerStruct) Recv(output string) (string, error) {
	ch, ok := c.channels[output]
	if !ok {
		return "", errors.New("chan not found")
	}

	data, ok := <-ch
	if !ok {
		return "undefined", nil
	}
	return data, nil
}

func New(size int) conveyer {
	return &conveyerStruct{
		size:     size,
		channels: make(map[string]chan string),
		handlers: make([]handlerInfo, 0),
	}
}
