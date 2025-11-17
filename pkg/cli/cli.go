package cli

import (
	"fmt"

	"Advent-Of-Code-Go/pkg/runner"
	"Advent-Of-Code-Go/pkg/scaffold"
)

func Run(year, day, part int, inputKind string, expect bool) error {
	cfg := runner.Config{
		Year:      year,
		Day:       day,
		Part:      part,
		InputKind: inputKind,
		Check:     expect,
	}

	res, err := runner.Run(cfg)
	if err != nil {
		return err
	}

	fmt.Printf("Answer: %s\n", res.Answer)
	if cfg.Check && res.Expected != "" {
		fmt.Printf("Expected: %s\n", res.Expected)
	}

	return nil
}

func Scaffold(year, day int) error {
	return scaffold.Generate(year, day)
}
