package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/egonelbre/adventofcode/must"
)

const pattern = "roygbv"

var lut = [256]byte{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	flag.Parse()
	infile := flag.Arg(0)
	input := strings.TrimSpace(string(must.Do(os.ReadFile(infile))))

	lutr := lut
	lutr['r'] = 6
	reorder := []byte(input)
	slices.SortFunc(reorder, func(a, b byte) int {
		return int(lutr[b]) - int(lutr[a])
	})

	input = string(reorder)
	fmt.Println(input)

	const N = len(pattern)
	position := 0
	for _, ix := range input {
		at := position % N
		next := int(lut[ix])
		if at < next {
			position = position - at + next
		} else {
			position = position + N - at + next
		}
	}
	fmt.Println(position)
}
