package handlers

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

const (
	forbiddenPrefix = "no decorator"
	prefixToAdd     = "decorated: "
	errorMessage    = "can't be decorated"
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, forbiddenPrefix) {
				return fmt.Errorf(errorMessage)
			}

			if !strings.HasPrefix(data, prefixToAdd) {
				data = prefixToAdd + data
			}

			select {
			case output <- data:

			case <-ctx.Done():
				return ctx.Err()
			}
		}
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

		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case outputs[idx] <- data:
				idx++
				if idx == len(outputs) {
					idx = 0
				}
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return nil
	}

	intermediate := make(chan string)

	var wg sync.WaitGroup
	wg.Add(len(inputs))

	for _, in := range inputs {
		go func(ch chan string) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-ch:
					if !ok {
						return
					}
					select {
					case intermediate <- data:
					case <-ctx.Done():
						return
					}
				}
			}
		}(in)
	}

	go func() {
		wg.Wait()
		close(intermediate)
	}()

	for {
		select {
		case <-ctx.Done():
			return nil

		case data, ok := <-intermediate:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no multiplexer") {
				continue
			}

			select {
			case output <- data:

			case <-ctx.Done():
				return nil
			}
		}
	}
}
