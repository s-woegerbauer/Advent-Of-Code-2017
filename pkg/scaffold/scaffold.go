package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
)

var template = `package day%02d

import (
	"strings"
	"Advent-Of-Code-Go/pkg/registry"
)

// Solver implements the year %d day %02d puzzle solutions.
type Solver struct{}

func init() {
	registry.Register(%d, %d, Solver{})
}

func (Solver) PartOne(input string) (string, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	_ = lines
	return "", nil
}

func (Solver) PartTwo(input string) (string, error) {
	return "", nil
}
`

func Generate(year, day int) error {
	solutionDir := filepath.Join("solutions", fmt.Sprintf("y%d", year), fmt.Sprintf("day%02d", day))
	if err := os.MkdirAll(solutionDir, 0o755); err != nil {
		return err
	}

	solutionFile := filepath.Join(solutionDir, "solution.go")
	if _, err := os.Stat(solutionFile); os.IsNotExist(err) {
		content := fmt.Sprintf(template, day, year, day, year, day)
		if err := os.WriteFile(solutionFile, []byte(content), 0o644); err != nil {
			return err
		}
	}

	inputsDir := filepath.Join("inputs", fmt.Sprintf("%d", year), fmt.Sprintf("day%02d", day))
	if err := os.MkdirAll(inputsDir, 0o755); err != nil {
		return err
	}

	for _, name := range []string{"sample.txt", "real.txt"} {
		path := filepath.Join(inputsDir, name)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			if err := os.WriteFile(path, []byte(""), 0o644); err != nil {
				return err
			}
		}
	}

	expectedFile := filepath.Join(inputsDir, "expected.json")
	if _, err := os.Stat(expectedFile); os.IsNotExist(err) {
		expectedContent := fmt.Sprintf(`{
  "p1-sample": "",
  "p2-sample": "",
}
`)
		if err := os.WriteFile(expectedFile, []byte(expectedContent), 0o644); err != nil {
			return err
		}
	}

	testFile := filepath.Join(solutionDir, "solution_test.go")
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		testContent := fmt.Sprintf(`package day%02d

import "testing"

func TestSolver(t *testing.T) {
	solver := Solver{}
	if solver.PartOne == nil || solver.PartTwo == nil {
		t.Fatalf("solver not implemented")
	}
}
`, day)
		if err := os.WriteFile(testFile, []byte(testContent), 0o644); err != nil {
			return err
		}
	}

	fmt.Printf("Scaffolded year %d day %d in %s\n", year, day, solutionDir)
	return nil
}
