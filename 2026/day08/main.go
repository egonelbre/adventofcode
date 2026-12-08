package main

import (
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"

	. "github.com/egonelbre/adventofcode/math"
	"github.com/egonelbre/adventofcode/must"
)

func main() {
	flag.Parse()

	for _, infile := range flag.Args() {
		fmt.Println("# ", infile)

		seed := ""
		passwordStart := 0
		passwordLength := 0
		for _, line := range SlurpFile(infile) {
			if after, ok := strings.CutPrefix(line, "Seed: "); ok {
				seed = after
			} else if after, ok := strings.CutPrefix(line, "Password start: "); ok {
				passwordStart = must.Do(strconv.Atoi(after))
			} else if after, ok := strings.CutPrefix(line, "Password length: "); ok {
				passwordLength = must.Do(strconv.Atoi(after))
			} else {
				Panicf("invalid line %q", line)
			}
		}

		passwordStart--

		pass := passwordAlgorithmBrute(seed, passwordStart, passwordLength)
		fmt.Printf("pass : %q\n", pass)

		pass = passwordAlgorithmTrace(seed, passwordStart, passwordLength)
		fmt.Printf("pass : %q\n", pass)

		pass = passwordAlgorithmTrace(seed, passwordStart+100000000000000, passwordLength)
		fmt.Printf("pass2: %q\n", pass)
	}
}

func passwordAlgorithmBrute(seed string, passwordStart, passwordLength int) string {
	buffer := slices.Grow([]byte(seed), passwordStart+passwordLength)
	at, n := 0, 1
	for {
		before := len(buffer)
		buffer = append(buffer, buffer[at:at+n]...)
		slices.Reverse(buffer[before:])
		at++
		n++

		if passwordStart+passwordLength < len(buffer) {
			return string(buffer[passwordStart : passwordStart+passwordLength])
		}
	}
}

func passwordAlgorithmTrace(seed string, passwordStart, passwordLength int) string {
	result := make([]byte, passwordLength)
	for i := range result {
		p := traceToSeed(passwordStart+i, len(seed))
		result[i] = seed[p]
	}
	return string(result)
}

func traceToSeed(p, seedLength int) int {
	for p >= seedLength {
		start, end := findBlock(p - seedLength)
		n := end - start
		source := n - 1
		//fmt.Printf("> p=%v n=%v start=%v end=%v source=%v\n", p, n, start, end, source)
		inblock := (p - seedLength) - start
		p = source + (n - 1) - inblock
	}
	return p
}

func findBlock(needle int) (start, end int) {
	head := 0
	for n := 1; ; n++ {
		// head:head+n
		if head <= needle && needle < head+n {
			return head, head + n
		}
		head += n
	}
}
