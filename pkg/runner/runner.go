package runner

import (
	"fmt"

	"Advent-Of-Code-Go/pkg/registry"
)

type Config struct {
	Year      int
	Day       int
	Part      int
	InputKind string
	Check     bool
}

type Result struct {
	Answer   string
	Expected string
}

func Run(cfg Config) (*Result, error) {
	if cfg.Check && cfg.InputKind == "sample" {
		if err := registry.LoadExpectations(cfg.Year, cfg.Day); err != nil {
			return nil, err
		}
	}

	inputs, err := registry.LoadInputs(cfg.Year, cfg.Day)
	if err != nil {
		return nil, err
	}

	day, err := registry.Lookup(cfg.Year, cfg.Day)
	if err != nil {
		return nil, err
	}

	var raw string
	switch cfg.InputKind {
	case "sample":
		raw = inputs.Sample
	case "real":
		raw = inputs.Real
	default:
		return nil, fmt.Errorf("unknown input kind: %s", cfg.InputKind)
	}

	var answer string
	switch cfg.Part {
	case 1:
		answer, err = day.PartOne(raw)
	case 2:
		answer, err = day.PartTwo(raw)
	default:
		return nil, fmt.Errorf("unsupported part: %d", cfg.Part)
	}
	if err != nil {
		return nil, err
	}

	result := &Result{Answer: answer}

	// Only compare with expected when checking the sample input.
	if cfg.Check && cfg.InputKind == "sample" {
		expected, err := registry.Expected(cfg.Year, cfg.Day, cfg.Part, cfg.InputKind)
		if err != nil {
			return nil, err
		}
		result.Expected = expected
		if expected != answer {
			return result, fmt.Errorf("answer mismatch: got %q, want %q", answer, expected)
		}
	}

	return result, nil
}
