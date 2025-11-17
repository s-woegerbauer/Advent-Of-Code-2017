package day17

import (
	"strings"
	"Advent-Of-Code-Go/pkg/registry"
)

// Solver implements the year 2017 day 17 puzzle solutions.
type Solver struct{}

func init() {
	registry.Register(2017, 17, Solver{})
}

func (Solver) PartOne(input string) (string, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	_ = lines
	return "", nil
}

func (Solver) PartTwo(input string) (string, error) {
	return "", nil
}
