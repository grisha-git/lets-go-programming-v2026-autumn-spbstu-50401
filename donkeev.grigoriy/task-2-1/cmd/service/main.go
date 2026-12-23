package main

import (
	"errors"
	"fmt"
)

const (
	minTemperature = 15
	maxTemperature = 30
)

var errUnknownOperation = errors.New("unknown operation")

type temperatureRange struct {
	lower int
	upper int
}

func (r *temperatureRange) apply(operator string, value int) error {
	switch operator {
	case ">=":
		r.lower = max(r.lower, value)

	case "<=":
		r.upper = min(r.upper, value)

	default:
		return fmt.Errorf("%w: %s", errUnknownOperation, operator)
	}

	return nil
}

func (r temperatureRange) optimal() int {
	if r.lower > r.upper {
		return -1
	}

	return r.lower
}

func main() {
}
