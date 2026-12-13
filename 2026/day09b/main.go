package main

import (
	"bytes"
	"cmp"
	"flag"
	"fmt"
	"iter"
	"maps"
	"math/bits"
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

		PrintSegments(base)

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

func Narrow(g *Grid[Tile]) bool {
	for step := 0; ; step++ {
		changed, ok := narrowStep(g)
		if !ok {
			return false
		}
		if changed == 0 {
			return true
		}
	}
}

func PrintSegments(g *Grid[Tile]) {
	for _, segment := range Segments(g) {
		for _, v := range segment.Path {
			t, _ := g.At(v)
			g.MustSet(v, t|Highlight)
		}

		fmt.Println("============")
		fmt.Println(segment.Path, segment.Loop)
		fmt.Println(g)

		for _, v := range segment.Path {
			t, _ := g.At(v)
			g.MustSet(v, t&^Highlight)
		}
	}
}

type Segment struct {
	Path []Vector
	Loop bool

	Head, Tail Tile
}

func Segments(g *Grid[Tile]) (segments []Segment) {
	walked := NewSet[Vector]()
	for at, tile := range g.All() {
		if walked.Has(at) {
			continue
		}

		walked.Add(at)
		if !tile.IsComplete() {
			continue
		}

		segment := discoverSegment(g, at, *tile)
		for _, v := range segment.Path {
			walked[v] = struct{}{}
		}

		segments = append(segments, segment)
	}

	return segments
}

func discoverSegment(g *Grid[Tile], at Vector, tile Tile) (seg Segment) {
	seg.Path = append(seg.Path, at)
	a, b := tile.CompleteDirs()

	for p, dir := range Walk(g, a, at) {
		if p == at {
			seg.Head = 0
			seg.Loop = true
			return
		}
		seg.Path = append(seg.Path, p)
		seg.Head = dir
	}

	slices.Reverse(seg.Path)

	for p, dir := range Walk(g, b, at) {
		seg.Path = append(seg.Path, p)
		seg.Tail = dir
	}

	return seg
}

func CountLoops(g *Grid[Tile]) (loops int) {
	walked := NewSet[Vector]()
	for at, tile := range g.All() {
		if walked.Has(at) {
			continue
		}

		walked.Add(at)
		if !tile.IsComplete() {
			continue
		}

		if checkLoop(g, walked, at, *tile) {
			loops++
		}
	}

	return loops
}

func checkLoop(g *Grid[Tile], checked Set[Vector], at Vector, tile Tile) bool {
	checked.Add(at)

	if !tile.IsFixed() {
		return false
	}
	if !tile.IsComplete() {
		return false
	}

	a, b := tile.CompleteDirs()
	for p := range Walk(g, a, at) {
		if p == at {
			return true
		}
		checked.Add(p)
	}
	for p := range Walk(g, b, at) {
		checked.Add(p)
	}

	return false
}

func Walk(g *Grid[Tile], dir Tile, at Vector) iter.Seq2[Vector, Tile] {
	return func(yield func(Vector, Tile) bool) {
		head := at
		for {
			next := dir.Advance(head)
			tile, _ := g.At(next)
			// completed a loop
			if next == at {
				_ = yield(at, 0)
				return
			}

			// found a tile where we don't know where to go
			if !tile.IsComplete() {
				break
			}

			nextdir := tile &^ dir.Reverse()
			if !yield(next, nextdir) {
				return
			}

			head, dir = next, nextdir
		}
	}
}

func narrowStep(g *Grid[Tile]) (changed int, ok bool) {
	var v Vector
	for v.Y = 0; v.Y < g.Size.Y; v.Y++ {
		for v.X = 0; v.X < g.Size.X; v.X++ {
			change, ok := narrowAt(g, v)
			if !ok {
				return changed, false
			}
			if change {
				changed++
			}
		}
	}
	return changed, true
}

func narrowAt(g *Grid[Tile], at Vector) (changed, ok bool) {
	c, t, r, d, l := g.Neighbors(at)
	if c.IsFixed() {
		return false, true
	}

	narrowed := constrain(t, r, d, l)
	if bits.OnesCount8(byte(narrowed)) < 2 {
		// nothing (or only one side) can connect
		return false, false
	}
	if bits.OnesCount8(byte(narrowed&completed(t, r, d, l))) > 2 {
		// three or more neighbours force a connection
		return false, false
	}
	if narrowed != c {
		g.MustSet(at, narrowed)
		return true, true
	}
	return false, true
}

func deduceAt(g *Grid[Tile], at Vector) (changed bool) {
	c, t, r, d, l := g.Neighbors(at)
	if c.IsFixed() {
		return false
	}

	narrowed := constrain(t, r, d, l)
	if narrowed != c && narrowed.IsFixed() {
		g.MustSet(at, narrowed)
		return true
	}

	return false
}

func completed(t, r, d, l Tile) Tile {
	tc, rc, dc, lc := complete[t], complete[r], complete[d], complete[l]
	return Tile(tc<<3 | rc<<2 | dc<<1 | lc<<0)
}

func constrain(t, r, d, l Tile) Tile {
	narrow := ((t&0b0010)<<2 | (r&0b0001)<<2 | (d&0b1000)>>2 | (l&0b0100)>>2)
	if narrow.IsFixed() {
		return narrow
	}

	exact := narrow & completed(t, r, d, l)
	if bits.OnesCount8(byte(exact)) == 2 {
		return exact
	}

	return narrow
}

func Repair(g *Grid[Tile]) {
	for step := 0; ; step++ {
		if repairPass(g) == 0 {
			return
		}
	}
}

func repairPass(g *Grid[Tile]) (repaired int) {
	backup := slices.Clone(g.Data)
	for at, tile := range g.All() {
		if tile.IsComplete() || *tile == Obstruction {
			continue
		}

		// partial is just what we know it might be
		partial := *tile
		ok := Tile(0)
		// done is the bitmask for things we know for certain
		_, t, r, d, l := g.Neighbors(at)
		certain := partial & completed(t, r, d, l)
		for _, maybe := range completeTiles {
			// check whether the tile matches our constraints
			if partial&maybe != maybe || certain&maybe != certain {
				continue
			}

			if validRepair(g, at, maybe) {
				ok |= maybe
			}

			copy(g.Data, backup)
		}

		if ok != *tile {
			*tile = ok
			Narrow(g)
			copy(backup, g.Data)
			repaired++
		}
	}

	return repaired
}

func validRepair(g *Grid[Tile], at Vector, with Tile) bool {
	g.Set(at, with)
	if !Narrow(g) {
		return false
	}
	if NeedsRepair(g) {
		return CountLoops(g) == 0
	}
	return CountLoops(g) == 1
}

func NeedsRepair(g *Grid[Tile]) bool {
	for _, tile := range g.Data {
		if !tile.IsFixed() {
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

type Tile byte

const (
	Obstruction = Tile(0b0000) // is an obstruction; no traces can pass through this tile.
	Damaged     = Tile(0b1111) // is a damaged trace. A trace clearly was supposed to be here, but you can't tell what shape it needs to be.
	Vertical    = Tile(0b1010) // is a vertical trace. It connects to the tiles above and below it.
	Horizontal  = Tile(0b0101) // is a horizontal trace. It connects to its left and right.
	CornerF     = Tile(0b0110) // connects to the tile below it and the tile to the right.
	Corner7     = Tile(0b0011) // connects to the tile below it and the tile to the left.
	CornerL     = Tile(0b1100) // connects to the tile above it and the tile to the right.
	CornerJ     = Tile(0b1001) // connects to the tile above it and the tile to the left.

	Up    = Tile(0b1000)
	Right = Tile(0b0100)
	Down  = Tile(0b0010)
	Left  = Tile(0b0001)

	// Special tag for printing
	Highlight = Tile(0b10000)
)

func (tile Tile) IsFixed() bool {
	return bits.OnesCount8(byte(tile)) <= 2
}

func (tile Tile) IsComplete() bool {
	return bits.OnesCount8(byte(tile)) == 2
}

func (tile Tile) Reverse() Tile {
	return reverse[tile]
}

func (tile Tile) Advance(at Vector) Vector {
	switch tile {
	case Up:
		return at.Add(Vector{Y: -1})
	case Right:
		return at.Add(Vector{X: 1})
	case Down:
		return at.Add(Vector{Y: 1})
	case Left:
		return at.Add(Vector{X: -1})
	default:
		panic("tile cannot be advanced")
	}
}

var complete = [0b10000]byte{
	Vertical:   1,
	Horizontal: 1,
	CornerF:    1,
	Corner7:    1,
	CornerL:    1,
	CornerJ:    1,
}

var completeTiles = [...]Tile{
	Vertical, Horizontal, CornerF, Corner7, CornerL, CornerJ,
}

var reverse = [0b10000]Tile{
	Up:    Down,
	Right: Left,
	Down:  Up,
	Left:  Right,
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

// CompleteDirs returns the directions a complete tile points at
func (tile Tile) CompleteDirs() (a, b Tile) {
	higher := tile & (tile - 1)
	return higher, tile &^ higher
}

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

var tileToRune = [...]string{
	Obstruction: " ",
	Damaged:     flex("·"),
	Vertical:    "┃",
	Horizontal:  "━",
	CornerF:     "┏",
	Corner7:     "┓",
	CornerL:     "┗",
	CornerJ:     "┛",

	// invalid states with one connection
	Up:    err("╹"),
	Right: err("╺"),
	Down:  err("╻"),
	Left:  err("╸"),

	// unnamed flexible states
	0b0111: flex("┳"),
	0b1011: flex("┫"),
	0b1101: flex("┻"),
	0b1110: flex("┣"),
}

func err(s string) string {
	return "\x1b[41m" + s + "\x1b[0m"
}

func flex(s string) string {
	return "\x1b[44m" + s + "\x1b[0m"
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
	if tile&Highlight != 0 {
		return err(tileToRune[tile&^Highlight])
	}
	return tileToRune[tile]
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
