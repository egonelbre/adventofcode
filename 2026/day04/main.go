package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/egonelbre/adventofcode/must"
)

const colors = "roygbv"

const mask = 0b111_111

var lut = [256]byte{
	'r': 1 << 0,
	'o': 1 << 1,
	'y': 1 << 2,
	'g': 1 << 3,
	'b': 1 << 4,
	'v': 1 << 5,
	'?': mask,
}

func main() {
	flag.Parse()

	for _, infile := range flag.Args() {
		infile = strings.TrimSpace(infile)
		input := must.Do(os.ReadFile(infile))

		fmt.Println("# ", infile)

		total := 0
		for line := range strings.SplitSeq(string(input), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}

			count := process(line)
			fmt.Printf("%4d: %q\n", count, line)
			total += count
		}

		fmt.Println("total:", total)

		single := strings.ReplaceAll(string(input), "\n", "")
		fmt.Println("single:", process(single))
	}
}

func process(line string) int {
	bits := []byte(line)
	for i, b := range bits {
		bits[i] = lut[b]
	}

next_size:
	for size := 1; size <= len(line); size++ {
		pattern := make([]byte, size)
		for i := range pattern {
			pattern[i] = mask
		}
		k := 0
		for _, b := range bits {
			pattern[k] &= b
			if pattern[k] == 0 {
				continue next_size
			}
			if k++; k >= size {
				k = 0
			}
		}

		fmt.Println(patternToRegex(pattern))
		return size
	}

	panic("should never happen")
}

func patternToRegex(v []byte) string {
	var r strings.Builder
	for _, b := range v {
		r.WriteString(bitmaskToRegex(b))
	}
	return r.String()
}

func bitmaskToRegex(v byte) string {
	r := ""
	for i := range 6 {
		if v&(1<<i) != 0 {
			r += string(rune(colors[i]))
		}
	}
	if len(r) == 0 {
		return "!"
	}
	if len(r) == 1 {
		return r
	}
	if len(r) == 6 {
		return "?"
	}
	return "[" + r + "]"
}
