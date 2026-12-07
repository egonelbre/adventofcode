package main

import (
	"flag"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/egonelbre/adventofcode/must"
)

func main() {
	flag.Parse()

	for _, infile := range flag.Args() {
		fmt.Println("# ", infile)

		graph := NewGraph()

		for _, line := range slurp(infile) {
			from, targets, _ := strings.Cut(line, "-")
			a := must.Do(strconv.Atoi(from))
			for to := range strings.SplitSeq(targets, ",") {
				b := must.Do(strconv.Atoi(to))
				graph.Edge(Light(a), Light(b))
			}
		}

		grid := process1(graph)
		process2(grid)
	}
}

type Light int

type Edge struct{ A, B Light }

type Graph struct {
	Edges map[Light][]Light
}

func NewGraph() *Graph {
	return &Graph{Edges: map[Light][]Light{}}
}

func (g *Graph) Remove(a, b Light) {
	g.Edges[a] = slices.DeleteFunc(g.Edges[a],
		func(x Light) bool {
			return x == b
		})
	g.Edges[b] = slices.DeleteFunc(g.Edges[b],
		func(x Light) bool {
			return x == a
		})
}

func (g *Graph) Edge(a, b Light) {
	g.Edges[a] = append(g.Edges[a], b)
	g.Edges[b] = append(g.Edges[b], a)
}

func process1(g *Graph) *Grid {
	totalCount := len(g.Edges)
	size := int(math.Sqrt(float64(totalCount)))

	var startingCorner Light
	var startingFriends []Light

	for from, friends := range g.Edges {
		if len(friends) == 2 {
			startingCorner = from
			startingFriends = friends
			break
		}
	}

	grid := NewGrid(Vector{X: size, Y: size})
	grid.Set(Vector{X: 0, Y: 0}, startingCorner)
	grid.Set(Vector{X: 0, Y: 1}, startingFriends[0])
	g.Remove(startingCorner, startingFriends[0])

	// fill y = 0, y = 1
	// _________
	// q  a  ?
	// r  b  ?
	//
	for x := 1; x < size; x++ {
		q := grid.MustAt(Vector{X: x - 1, Y: 0})
		r := grid.MustAt(Vector{X: x - 1, Y: 1})

		var a Light
		// a should have a single friend
		if qs, ok := g.Edges[q]; ok {
			if len(qs) != 1 {
				panic("unexpected: a has more friends")
			}
			a = qs[0]
			grid.Set(Vector{X: x, Y: 0}, a)
			g.Remove(q, a)
		} else {
			panic("unexpected: a is missing friends")
		}

		var c Light
		c, g.Edges[a], g.Edges[r] = combinedFriend(g.Edges[a], g.Edges[r])

		grid.Set(Vector{X: x, Y: 1}, c)
		g.Remove(a, c)
		g.Remove(r, c)
	}

	for y := 2; y < size; y++ {
		// | q  x
		// | a  ?

		q := grid.MustAt(Vector{X: 0, Y: y - 1})
		qs := g.Edges[q]
		if len(qs) != 1 {
			panic("unexpected: q does not have one friend")
		}
		grid.Set(Vector{X: 0, Y: y}, qs[0])
		g.Remove(q, qs[0])

		for x := 1; x < size; x++ {
			// | x  q
			// | r  b
			q := grid.MustAt(Vector{X: x, Y: y - 1})
			r := grid.MustAt(Vector{X: x - 1, Y: y})
			var c Light
			c, g.Edges[q], g.Edges[r] = combinedFriend(g.Edges[q], g.Edges[r])
			grid.Set(Vector{X: x, Y: y}, c)
			g.Remove(q, c)
			g.Remove(r, c)
		}
	}

	for y := range size {
		for x := range size {
			fmt.Printf("%-5v ", grid.MustAt(Vector{X: x, Y: y}))
		}
		fmt.Print("\n")
	}

	middle := size / 2
	m := grid.MustAt(Vector{X: middle, Y: middle})
	fmt.Printf("middle: %v\n", m)

	return grid
}

func process2(grid *Grid) int {
	// a: 1 at Vector{X: 47, Y: 30}
	// b: 2 at Vector{X: 29, Y: 59}
	// c: 3 at Vector{X: 56, Y: 35}

	ea := Vector{X: 47, Y: 30}
	eb := Vector{X: 29, Y: 59}
	ec := Vector{X: 56, Y: 35}

	eab := eb.Sub(ea)
	eac := ec.Sub(ea)

	a := grid.MustFind(1)
	b := grid.MustFind(2)
	c := grid.MustFind(3)

	ab := b.Sub(a)
	ac := c.Sub(a)

	// brute force the rotation and flips
	flip := Vector{}
	swap := false
	for diag := 0; diag <= 1; diag += 1 {
		for dy := -1; dy <= 1; dy += 2 {
			for dx := -1; dx <= 1; dx += 2 {
				try := Vector{X: dx, Y: dy}
				qab := ab.Mul(try)
				qac := ac.Mul(try)

				if diag == 1 {
					qab = qab.Swap()
					qac = qac.Swap()
				}

				if qab == eab && qac == eac {
					flip = try
					swap = diag == 1
					break
				}
			}
		}
	}

	next := NewGrid(grid.Size)
	for y := range grid.Size.Y {
		for x := range grid.Size.X {
			at := Vector{X: x, Y: y}
			light := grid.MustAt(at)

			at = at.Mul(flip)
			if at.X < 0 {
				at.X += grid.Size.X
			}
			if at.Y < 0 {
				at.Y += grid.Size.Y
			}
			if swap {
				at = at.Swap()
			}

			next.Set(at, light)
		}
	}

	{
		a := next.MustFind(1)
		offset := ea.Sub(a)

		t := next.MustFind(2026)
		fmt.Printf("2026 is at %v\n", t.Add(offset))
	}

	return 0
}

func combinedFriend(as, bs []Light) (c Light, nas, nbs []Light) {
	for i, a := range as {
		for k, b := range bs {
			if a == b {
				as = slices.Delete(as, i, i+1)
				bs = slices.Delete(bs, k, k+1)
				return a, as, bs
			}
		}
	}
	panic("no friend found")
}

type (
	Vector struct{ X, Y int }
	Grid   struct {
		Size Vector
		Data []Light
	}
)

func NewGrid(size Vector) *Grid {
	return &Grid{
		Size: size,
		Data: make([]Light, size.X*size.Y),
	}
}

func (g *Grid) Find(light Light) (Vector, bool) {
	for i, x := range g.Data {
		if x == light {
			return Vector{
				X: i % g.Size.X,
				Y: i / g.Size.X,
			}, true
		}
	}
	return Vector{}, false
}

func (g *Grid) MustFind(light Light) Vector {
	at, ok := g.Find(light)
	if !ok {
		panic("did not find light")
	}
	return at
}

func (g *Grid) At(p Vector) (r Light, ok bool) {
	if p.X < 0 || p.Y < 0 {
		return 0, false
	}
	if p.X >= g.Size.X || p.Y >= g.Size.Y {
		return 0, false
	}
	return g.Data[p.Y*g.Size.X+p.X], true
}

func (g *Grid) MustAt(p Vector) Light {
	r, ok := g.At(p)
	if !ok {
		panic(fmt.Sprintf("not valid %v", p))
	}
	return r
}

func (g *Grid) Set(p Vector, r Light) (ok bool) {
	if p.X < 0 || p.Y < 0 {
		return false
	}
	if p.X >= g.Size.X || p.Y >= g.Size.Y {
		return false
	}
	g.Data[p.Y*g.Size.X+p.X] = r
	return true
}

func (a Vector) Add(b Vector) Vector {
	return Vector{a.X + b.X, a.Y + b.Y}
}

func (a Vector) Mul(b Vector) Vector {
	return Vector{a.X * b.X, a.Y * b.Y}
}

func (a Vector) MulX(r1, r2 Vector) Vector {
	return Vector{
		X: a.X*r1.X + a.X*r1.Y,
		Y: a.Y*r2.X + a.Y*r2.Y,
	}
}

func (a Vector) Sub(b Vector) Vector {
	return Vector{a.X - b.X, a.Y - b.Y}
}

func (a Vector) Swap() Vector {
	return Vector{X: a.Y, Y: a.X}
}
