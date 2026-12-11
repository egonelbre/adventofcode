package main

import (
	"bytes"
	"cmp"
	"flag"
	"fmt"
	"iter"
	"maps"
	"os"
	"runtime/pprof"
	"slices"
	"strings"
	"time"

	. "github.com/egonelbre/adventofcode/math"
	"github.com/egonelbre/adventofcode/must"
)

type Pair struct {
	Input  string
	Deduce string
	Repair string
}

func main() {
	go func() {
		f, _ := os.Create("cpu.prof")
		defer f.Close()
		pprof.StartCPUProfile(f)
		time.Sleep(30 * time.Second)
		pprof.StopCPUProfile()
		fmt.Println("profile written")
	}()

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

		Narrow(base)
		fmt.Println("narrowed:")
		fmt.Print(base, "\n")

		Repair(base)
		fmt.Println("repaired:")
		fmt.Print(base, "\n")

		if pair.Repair != "" {
			repair := ParseGrid(pair.Repair)
			if !base.Eq(repair) {
				fmt.Println("wrong result for repair, expected:")
				fmt.Println(repair)
			} else {
				fmt.Println("repair ok")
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
	}
}

func Repair(g *Grid[Tile]) {
	inpath := NewGrid[bool](g.Size)
	if !repair(g, inpath, Vector{Y: 1}, Vector{X: 0, Y: 0}) {
		panic("repair finished without completion")
	}
}

func Narrow(g *Grid[Tile]) {
	for step := 0; ; step++ {
		if narrowStep(g) == 0 {
			break
		}
	}
}

func narrowStep(g *Grid[Tile]) (changed int) {
	var v Vector
	for v.Y = 0; v.Y < g.Size.Y; v.Y++ {
		for v.X = 0; v.X < g.Size.X; v.X++ {
			if narrowAt(g, v) {
				changed++
			}
		}
	}
	return changed
}

func narrowAt(g *Grid[Tile], at Vector) bool {
	c, t, r, b, l := g.Neighbors(at)
	narrowed := c & constraint(t, r, b, l)
	if narrowed != c {
		g.MustSet(at, narrowed)
		return true
	}
	return false
}

func constraint(t, r, b, l Tile) Tile {
	return ((t&0b0010)<<2 | (r&0b0001)<<2 | (b&0b1000)>>2 | (l&0b0100)>>2)
}

func repair(g *Grid[Tile], inpath *Grid[bool], pre, at Vector) bool {
	// have we already visited the location?
	seen, _ := inpath.At(at)
	if seen {
		if !IsDamaged(g) {
			return true
		}
		// a loop or dead end
		return false
	}

	// mark it as being in the current path
	inpath.Set(at, true)

	current, _ := g.At(at)
	if current == Obstruction {
		panic("should not happen")
	}

	// is it already determined?
	if current != Damaged {
		dir := at.Sub(pre)
		offset := current.Next(dir)
		next := at.Add(offset)
		if repair(g, inpath, at, next) {
			return true
		}
		inpath.Set(at, false)
		return false
	}

	for tile, next := range TileOptions(g, pre, at) {
		g.Set(at, tile)
		if repair(g, inpath, at, next) {
			return true
		}
	}

	g.Set(at, Damaged)

	inpath.Set(at, false)
	return false
}

func TileOptions(g *Grid[Tile], pre, at Vector) iter.Seq2[Tile, Vector] {
	return func(yield func(Tile, Vector) bool) {
		dir := at.Sub(pre)

		top, _ := g.At(Vector{X: at.X, Y: at.Y - 1})
		t := top.ToBottom()

		bottom, _ := g.At(Vector{X: at.X, Y: at.Y + 1})
		b := bottom.ToTop()

		left, _ := g.At(Vector{X: at.X - 1, Y: at.Y})
		l := left.ToRight()

		right, _ := g.At(Vector{X: at.X + 1, Y: at.Y})
		r := right.ToLeft()

		if tile := CornerF; mand(-t, r, b, -l) {
			if !yield(tile, at.Add(tile.Next(dir))) {
				return
			}
		}
		if tile := Corner7; mand(-t, -r, b, l) {
			if !yield(tile, at.Add(tile.Next(dir))) {
				return
			}
		}
		if tile := CornerL; mand(t, r, -b, -l) {
			if !yield(tile, at.Add(tile.Next(dir))) {
				return
			}
		}
		if tile := CornerJ; mand(t, -r, -b, l) {
			if !yield(tile, at.Add(tile.Next(dir))) {
				return
			}
		}
		if tile := Horizontal; mand(-t, r, -b, l) {
			if !yield(tile, at.Add(tile.Next(dir))) {
				return
			}
		}
		if tile := Vertical; mand(t, -r, b, -l) {
			if !yield(tile, at.Add(tile.Next(dir))) {
				return
			}
		}
	}
}

// maybe-and returns true when none of the arguments are false.
func mand(x, y, z, w Maybe) bool {
	return x != False && y != False && z != False && w != False
}

func IsDamaged(g *Grid[Tile]) bool {
	for _, tile := range g.Data {
		if tile.IsDamaged() {
			return true
		}
	}
	return false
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
	match(&changed, tile, CornerF, -t, -l)
	match(&changed, tile, Corner7, -t, -r)
	match(&changed, tile, CornerL, -b, -l)
	match(&changed, tile, CornerJ, -b, -r)
	match(&changed, tile, Horizontal, -t, -b)
	match(&changed, tile, Vertical, -l, -r)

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
	False   = -1
	True    = 1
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

var tileEnds = [...][2]Vector{
	Vertical:   {{X: +0, Y: -1}, {X: +0, Y: +1}},
	Horizontal: {{X: -1, Y: +0}, {X: +1, Y: +0}},
	CornerF:    {{X: +1, Y: +0}, {X: +0, Y: +1}},
	Corner7:    {{X: -1, Y: +0}, {X: +0, Y: +1}},
	CornerL:    {{X: +1, Y: +0}, {X: +0, Y: -1}},
	CornerJ:    {{X: -1, Y: +0}, {X: +0, Y: -1}},
}

func (tile Tile) Next(in Vector) Vector {
	switch tile {
	case Vertical:
		if in.Y == -1 {
			return Vector{Y: -1}
		} else {
			return Vector{Y: 1}
		}
	case Horizontal:
		if in.X == -1 {
			return Vector{X: -1}
		} else {
			return Vector{X: 1}
		}
	case CornerF:
		if in.Y == -1 {
			return Vector{X: 1}
		} else {
			return Vector{Y: 1}
		}
	case Corner7:
		if in.Y == -1 {
			return Vector{X: -1}
		} else {
			return Vector{Y: 1}
		}
	case CornerL:
		if in.Y == 1 {
			return Vector{X: 1}
		} else {
			return Vector{Y: -1}
		}
	case CornerJ:
		if in.Y == 1 {
			return Vector{X: -1}
		} else {
			return Vector{Y: -1}
		}
	}
	panic("invalid")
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
		} else if name, ok := strings.CutSuffix(x, ".repair.txt"); ok {
			p := byname[name]
			p.Repair = x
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
