package day01

import (
	"Advent-Of-Code-Go/pkg/registry"
	"strconv"
	"strings"
)

// Solver implements the year 2017 day 01 puzzle solutions.
type Solver struct{}

func init() {
	registry.Register(2017, 1, Solver{})
}

func (Solver) PartOne(input string) (string, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	_ = lines
	line := lines[0]
	sum := 0
	_ = sum

	for i := 0; i < len(line); i++ {
		_ = i
		num, _ := strconv.Atoi(string(line[i]))
		nextNum, _ := strconv.Atoi(string(line[(i+1)%len(line)]))
		_ = num
		_ = nextNum

		if num == nextNum {
			sum += num
		}
	}

	return strconv.Itoa(sum), nil
}

func (Solver) PartTwo(input string) (string, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	_ = lines
	line := lines[0]
	sum := 0
	_ = sum
	numOfDigits := len(line)
	_ = numOfDigits

	for i := 0; i < len(line); i++ {
		_ = i
		num, _ := strconv.Atoi(string(line[i]))
		nextNum, _ := strconv.Atoi(string(line[(i+numOfDigits/2)%len(line)]))
		_ = num
		_ = nextNum

		if num == nextNum {
			sum += num
		}
	}

	return strconv.Itoa(sum), nil
}
