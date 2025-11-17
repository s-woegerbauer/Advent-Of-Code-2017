package registry

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

type Day interface {
	PartOne(input string) (string, error)
	PartTwo(input string) (string, error)
}

type Inputs struct {
	Sample string
	Real   string
}

var (
	days               = map[string]Day{}
	expectations       = map[string]string{}
	expectationsLoaded = map[string]bool{}
	registryMu         sync.RWMutex
)

func key(year, day int) string {
	return fmt.Sprintf("%d-%02d", year, day)
}

func expectationKey(year, day, part int, inputKind string) string {
	return fmt.Sprintf("%s-p%d-%s", key(year, day), part, inputKind)
}

func Register(year, day int, solution Day) {
	registryMu.Lock()
	defer registryMu.Unlock()
	days[key(year, day)] = solution
}

func Lookup(year, day int) (Day, error) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	d, ok := days[key(year, day)]
	if !ok {
		return nil, fmt.Errorf("day %d-%02d not registered", year, day)
	}
	return d, nil
}

func SetExpected(year, day, part int, inputKind, value string) {
	registryMu.Lock()
	expectations[expectationKey(year, day, part, inputKind)] = value
	registryMu.Unlock()
}

func Expected(year, day, part int, inputKind string) (string, error) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	value, ok := expectations[expectationKey(year, day, part, inputKind)]
	if !ok {
		return "", fmt.Errorf("missing expected answer for %d-%02d part %d %s", year, day, part, inputKind)
	}
	return value, nil
}

func LoadInputs(year, day int) (Inputs, error) {
	base := filepath.Join("inputs", fmt.Sprintf("%d", year), fmt.Sprintf("day%02d", day))
	sample, err := os.ReadFile(filepath.Join(base, "sample.txt"))
	if err != nil {
		return Inputs{}, fmt.Errorf("read sample input: %w", err)
	}
	real, err := os.ReadFile(filepath.Join(base, "real.txt"))
	if err != nil {
		return Inputs{}, fmt.Errorf("read real input: %w", err)
	}
	return Inputs{Sample: string(sample), Real: string(real)}, nil
}

func LoadExpectations(year, day int) error {
	registryMu.Lock()
	defer registryMu.Unlock()

	k := key(year, day)
	if expectationsLoaded[k] {
		return nil
	}

	path := filepath.Join("inputs", fmt.Sprintf("%d", year), fmt.Sprintf("day%02d", day), "expected.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("expected answers missing: %s", path)
		}
		return fmt.Errorf("read expectations: %w", err)
	}

	var payload map[string]string
	if err := json.Unmarshal(data, &payload); err != nil {
		var raw map[string]json.RawMessage
		if derr := json.Unmarshal(data, &raw); derr == nil {
			var problems []string
			for rk, rv := range raw {
				var s string
				if err2 := json.Unmarshal(rv, &s); err2 != nil {
					val := string(rv)
					if len(val) > 200 {
						val = val[:200] + "..."
					}
					problems = append(problems, fmt.Sprintf("%q: not a string (value=%s)", rk, val))
				}
			}
			if len(problems) > 0 {
				return fmt.Errorf("parse expectations: %w; path=%s; problems: %s", err, path, strings.Join(problems, "; "))
			}
		}
		return fmt.Errorf("parse expectations: %w; path=%s", err, path)
	}

	for kRaw, v := range payload {
		part, inputKind, err := parseExpectationKey(kRaw)
		if err != nil {
			return fmt.Errorf("invalid expected key %q: %w", kRaw, err)
		}
		expectations[expectationKey(year, day, part, inputKind)] = v
	}

	expectationsLoaded[k] = true
	return nil
}

func parseExpectationKey(raw string) (int, string, error) {
	segs := strings.Split(raw, "-")
	if len(segs) != 2 {
		return 0, "", fmt.Errorf("expected format p<part>-<input>")
	}
	if !strings.HasPrefix(segs[0], "p") {
		return 0, "", fmt.Errorf("part segment must start with 'p'")
	}
	part, err := strconv.Atoi(strings.TrimPrefix(segs[0], "p"))
	if err != nil {
		return 0, "", fmt.Errorf("parse part: %w", err)
	}
	inputKind := segs[1]
	if inputKind == "" {
		return 0, "", fmt.Errorf("input kind missing")
	}
	return part, inputKind, nil
}
