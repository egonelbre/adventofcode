package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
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

	for _, infile := range flag.Args() {
		infile = strings.TrimSpace(infile)
		input := must.Do(os.ReadFile(infile))

		fmt.Println("# ", infile)
		grid, err := ParseGrid(input)
		if err != nil {
			fmt.Printf("failed parsing: %v\n", err)
			continue
		}
		process1(grid)
		process2(grid)
	}
}

func process1(grid *Grid) {
	count := 0
	for y := 0; y < grid.Size.Y; y++ {
		for x := 0; x < grid.Size.X; x++ {
			at := Vector{x, y}
			tl, _ := grid.At(at)
			if tl != '#' {
				continue
			}

			size := 1
			for {
				tr, ok1 := grid.At(at.Add(Vector{X: size}))
				bl, ok2 := grid.At(at.Add(Vector{Y: size}))
				br, ok3 := grid.At(at.Add(Vector{X: size, Y: size}))
				if !(ok1 && ok2 && ok3) {
					break
				}
				if tr == '#' && bl == '#' && br == '#' {
					count++
				}
				size++
			}
		}
	}
	fmt.Println("count: ", count)
}

func process2(grid *Grid) {
	count := 0
	for y := 0; y < grid.Size.Y; y++ {
		for x := 0; x < grid.Size.X; x++ {
			at := Vector{x, y}
			tl, _ := grid.At(at)
			if tl != '#' {
				continue
			}

			size := 1
			for size <= grid.Size.X {
				for rot := 0; rot < size; rot++ {
					/*
						fmt.Println(
							at,
							size, rot,
							at.Add(Vector{X: size - rot, Y: rot}),
							at.Add(Vector{X: -rot, Y: size - rot}),
							at.Add(Vector{X: size - 2*rot, Y: size}),
						)
					*/
					tr, ok1 := grid.At(at.Add(Vector{X: size - rot, Y: rot}))
					bl, ok2 := grid.At(at.Add(Vector{X: -rot, Y: size - rot}))
					br, ok3 := grid.At(at.Add(Vector{X: size - 2*rot, Y: size}))
					if !(ok1 && ok2 && ok3) {
						continue
					}
					if tr == '#' && bl == '#' && br == '#' {
						count++
					}
				}
				size++
			}
		}
	}
	fmt.Println("count+rot: ", count)
}

type Vector struct{ X, Y int }

func (a Vector) Add(b Vector) Vector {
	return Vector{a.X + b.X, a.Y + b.Y}
}

type Grid struct {
	Size Vector
	Data []byte
}

func ParseGrid(data []byte) (*Grid, error) {
	grid := &Grid{}
	for row := range bytes.SplitSeq(data, []byte{'\n'}) {
		row = bytes.TrimSpace(row)
		if len(row) == 0 {
			continue
		}

		if grid.Size.X == 0 {
			grid.Size.X = len(row)
		}
		grid.Size.Y++

		if grid.Size.X != len(row) {
			return nil, fmt.Errorf("inconsistent width %v", grid.Size.X)
		}
		grid.Data = append(grid.Data, row...)
	}

	return grid, nil
}

func (g *Grid) At(p Vector) (r byte, ok bool) {
	if p.X < 0 || p.Y < 0 {
		return 0, false
	}
	if p.X >= g.Size.X || p.Y >= g.Size.Y {
		return 0, false
	}
	return g.Data[p.Y*g.Size.X+p.X], true
}
