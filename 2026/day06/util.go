package main

import (
	"os"
	"strings"

	"github.com/egonelbre/adventofcode/must"
)

func slurp(file string) []string {
	xs := []string{}
	input := must.Do(os.ReadFile(file))
	for line := range strings.Lines(string(input)) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		xs = append(xs, line)
	}
	return xs
}
