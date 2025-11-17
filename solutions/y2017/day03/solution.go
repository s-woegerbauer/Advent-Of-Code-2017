package day03

import (
	"Advent-Of-Code-Go/pkg/registry"
	"math"
	"strconv"
	"strings"
)

// Solver implements the year 2017 day 03 puzzle solutions.
type Solver struct{}

func init() {
	registry.Register(2017, 3, Solver{})
}

func (Solver) PartOne(input string) (string, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	n, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil {
		return "", err
	}
	if n == 1 {
		return "0", nil
	}

	k := int(math.Ceil((math.Sqrt(float64(n)) - 1.0) / 2.0))
	side := 2*k + 1
	maxOnRing := side * side

	stepsFromMax := maxOnRing - n
	sideLen := 2 * k
	offset := stepsFromMax % sideLen

	dist := k + int(math.Abs(float64(offset-k)))
	return strconv.Itoa(dist), nil
}

func (Solver) PartTwo(input string) (string, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	target, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil {
		return "", err
	}

	values := make(map[[2]int]int)
	values[[2]int{0, 0}] = 1

	dirs := [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	x, y := 0, 0
	dirIdx := 0

	for stepLen := 1; ; stepLen++ {
		for rep := 0; rep < 2; rep++ {
			dx := dirs[dirIdx%4][0]
			dy := dirs[dirIdx%4][1]
			for step := 0; step < stepLen; step++ {
				x += dx
				y += dy

				sum := 0
				for nx := x - 1; nx <= x+1; nx++ {
					for ny := y - 1; ny <= y+1; ny++ {
						if nx == x && ny == y {
							continue
						}
						sum += values[[2]int{nx, ny}]
					}
				}
				values[[2]int{x, y}] = sum
				if sum > target {
					return strconv.Itoa(sum), nil
				}
			}
			dirIdx++
		}
	}
}
