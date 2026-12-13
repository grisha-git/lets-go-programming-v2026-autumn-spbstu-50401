package conveyer

import "context"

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
