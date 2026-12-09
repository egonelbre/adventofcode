package main

import (
	"bytes"
	"cmp"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	. "github.com/egonelbre/adventofcode/math"
	"github.com/egonelbre/adventofcode/must"
)

type Pair struct {
	Input  string
	Deduce string
}

func main() {
	flag.Parse()
	pairs := ParsePairs(flag.Args())

	for _, pair := range pairs {
		fmt.Println("\n\n###############")
		fmt.Print("# ", pair.Input, "\n\n")

		base := ParseGrid(pair.Input)
		fmt.Println("input:")
		fmt.Print(base, "\n")

		Deduce(base)
		fmt.Println("deduced:")
		fmt.Print(base, "\n")

		if pair.Deduce != "" {
			deduce := ParseGrid(pair.Deduce)
			if !base.Eq(deduce) {
				fmt.Println("wrong result for deduction, expected:")
				fmt.Println(deduce)
			} else {
				fmt.Println("deduce ok")
			}
		}

		fmt.Println("cost:", Cost(base))
	}
}

func Deduce(g *Grid[Tile]) {
	for step := 0; ; step++ {
		_ = step
		changed := deduceStep(g)
		if !changed {
			break
		}
		/*
			fmt.Println("----", step)
			fmt.Println(g)
			if !changed {
				fmt.Println("no change")
				break
			}
		*/
	}
}

func Cost(g *Grid[Tile]) int {
	var v Vector
	total := 0
	for v.Y = 0; v.Y < g.Size.Y; v.Y++ {
		for v.X = 0; v.X < g.Size.X; v.X++ {
			tile, _ := g.At(v)
			baseCost := tileCost[tile]
			if baseCost == 0 {
				continue
			}

			positionFactor := 1 + v.X*1000 + v.Y
			total += baseCost * positionFactor
		}
	}
	return total
}

func deduceStep(g *Grid[Tile]) (changed bool) {
	var v Vector
	for v.Y = 0; v.Y < g.Size.Y; v.Y++ {
		for v.X = 0; v.X < g.Size.X; v.X++ {
			if deduceAt(g, v) {
				changed = true
			}
		}
	}

	return changed
}

func deduceAt(g *Grid[Tile], v Vector) (changed bool) {
	tile, _ := g.PtrAt(v)
	if !tile.IsDamaged() {
		return false
	}

	top, _ := g.At(Vector{X: v.X, Y: v.Y - 1})
	t := top.ToBottom()

	bottom, _ := g.At(Vector{X: v.X, Y: v.Y + 1})
	b := bottom.ToTop()

	left, _ := g.At(Vector{X: v.X - 1, Y: v.Y})
	l := left.ToRight()

	right, _ := g.At(Vector{X: v.X + 1, Y: v.Y})
	r := right.ToLeft()

	// blocked off corners
	match(&changed, tile, CornerF, ^t, ^l)
	match(&changed, tile, Corner7, ^t, ^r)
	match(&changed, tile, CornerL, ^b, ^l)
	match(&changed, tile, CornerJ, ^b, ^r)
	match(&changed, tile, Horizontal, ^t, ^b)
	match(&changed, tile, Vertical, ^l, ^r)

	// singular connections
	match(&changed, tile, CornerF, b, r)
	match(&changed, tile, Corner7, b, l)
	match(&changed, tile, CornerL, t, r)
	match(&changed, tile, CornerJ, t, l)
	match(&changed, tile, Horizontal, l, r)
	match(&changed, tile, Vertical, t, b)

	return changed
}

type Tile byte

const (
	Obstruction = Tile(iota) // is an obstruction; no traces can pass through this tile.
	Damaged                  // is a damaged trace. A trace clearly was supposed to be here, but you can't tell what shape it needs to be.
	Vertical                 // is a vertical trace. It connects to the tiles above and below it.
	Horizontal               // is a horizontal trace. It connects to its left and right.
	CornerF                  // connects to the tile below it and the tile to the right.
	Corner7                  // connects to the tile below it and the tile to the left.
	CornerL                  // connects to the tile above it and the tile to the right.
	CornerJ                  // connects to the tile above it and the tile to the left.
)

func match(changed *bool, tile *Tile, target Tile, conditions ...Maybe) {
	for _, c := range conditions {
		if !c.IsTrue() {
			return
		}
	}

	*changed = true
	*tile = target
}

var byteToTile = [...]Tile{
	'#': Obstruction,
	'.': Damaged,
	'|': Vertical,
	'-': Horizontal,
	'F': CornerF,
	'7': Corner7,
	'L': CornerL,
	'J': CornerJ,
}

func (tile Tile) IsDamaged() bool { return tile == Damaged }

type Maybe int8

const (
	Unknown = 0
	False   = -2
	True    = 2
)

func (m Maybe) IsTrue() bool {
	return m > 0
}

func (m Maybe) IsFalse() bool {
	return m < 0
}

func (m Maybe) String() string {
	if m == 0 {
		return "?"
	}
	if m.IsTrue() {
		return "1"
	} else {
		return "0"
	}
}

func (tile Tile) ToLeft() Maybe {
	if tile == Damaged {
		return Unknown
	}
	if tile == Horizontal || tile == Corner7 || tile == CornerJ {
		return True
	}
	return False
}

func (tile Tile) ToRight() Maybe {
	if tile == Damaged {
		return Unknown
	}
	if tile == Horizontal || tile == CornerF || tile == CornerL {
		return True
	}
	return False
}

func (tile Tile) ToTop() Maybe {
	if tile == Damaged {
		return Unknown
	}
	if tile == Vertical || tile == CornerL || tile == CornerJ {
		return True
	}
	return False
}

func (tile Tile) ToBottom() Maybe {
	if tile == Damaged {
		return Unknown
	}
	if tile == Vertical || tile == CornerF || tile == Corner7 {
		return True
	}
	return False
}

var tileToRune = [...]rune{
	Obstruction: '█',
	Damaged:     '·',
	Vertical:    '┃',
	Horizontal:  '━',
	CornerF:     '┏',
	Corner7:     '┓',
	CornerL:     '┗',
	CornerJ:     '┛',
}

var tileCost = [...]int{
	Obstruction: 0,
	Damaged:     0,
	Vertical:    2,
	Horizontal:  3,
	CornerF:     5,
	Corner7:     7,
	CornerL:     11,
	CornerJ:     13,
}

func (tile Tile) String() string {
	if tile == Damaged {
		return "\x1b[36m" + "·" + "\x1b[0m"
	}
	return string(tileToRune[tile])
}

func ParseGrid(infile string) *Grid[Tile] {
	data := must.Do(os.ReadFile(infile))
	lines := bytes.Split(data, []byte{'\n'})

	g := NewGrid[Tile](Vector{
		X: len(lines[0]),
		Y: len(lines),
	})

	for y, line := range lines {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		for x, v := range line {
			g.MustSet(Vector{X: x, Y: y}, byteToTile[v])
		}
	}

	return g
}

func ParsePairs(xs []string) []Pair {
	byname := map[string]Pair{}
	for _, x := range xs {
		if name, ok := strings.CutSuffix(x, ".deduce.txt"); ok {
			p := byname[name]
			p.Deduce = x
			byname[name] = p
		} else if name, ok := strings.CutSuffix(x, ".txt"); ok {
			p := byname[name]
			p.Input = x
			byname[name] = p
		} else {
			Panicf("unhandled file %q", x)
		}
	}

	pairs := slices.Collect(maps.Values(byname))
	slices.SortFunc(pairs, func(a, b Pair) int {
		return cmp.Compare(a.Input, b.Input)
	})

	return pairs
}

func count(x, y, z, w Maybe) (r int) {
	if x.IsTrue() {
		r++
	}
	if y.IsTrue() {
		r++
	}
	if z.IsTrue() {
		r++
	}
	if w.IsTrue() {
		r++
	}
	return r
}

func btoi(v bool) int {
	if v {
		return 1
	}
	return 0
}
