package day02

import (
	"Advent-Of-Code-Go/pkg/registry"
	"strconv"
	"strings"
)

type Solver struct{}

func init() {
	registry.Register(2017, 2, Solver{})
}

func (Solver) PartOne(input string) (string, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	sum := 0

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		fields := strings.Fields(line)
		maxN := -1
		minN := int(^uint(0) >> 1)

		for _, f := range fields {
			num, err := strconv.Atoi(strings.TrimSpace(f))
			if err != nil {
				return "", err
			}

			if num > maxN {
				maxN = num
			}
			if num < minN {
				minN = num
			}
		}

		sum += maxN - minN
	}

	return strconv.Itoa(sum), nil
}

func (Solver) PartTwo(input string) (string, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	sum := 0

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		fields := strings.Fields(line)

		for _, f := range fields {
			num, err := strconv.Atoi(strings.TrimSpace(f))
			if err != nil {
				return "", err
			}

			for _, f2 := range fields {
				num2, err := strconv.Atoi(strings.TrimSpace(f2))
				if err != nil {
					return "", err
				}

				if num != num2 && num%num2 == 0 {
					if num%num2 == 0 {
						sum += num / num2
					}

					if num2%num == 0 {
						sum += num2 / num
					}
				}
			}
		}

	}

	return strconv.Itoa(sum), nil
}
