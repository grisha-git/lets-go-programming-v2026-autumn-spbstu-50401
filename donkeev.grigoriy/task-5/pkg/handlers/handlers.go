package handlers

import (
	"context"
	"fmt"
	"strings"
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
