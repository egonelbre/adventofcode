package math

import (
	"fmt"
	"iter"
	"strings"
)

type Grid[T comparable] struct {
	Size Vector
	Data []T
}

func NewGrid[T comparable](size Vector) *Grid[T] {
	return &Grid[T]{Size: size, Data: make([]T, size.X*size.Y)}
}

func (g *Grid[T]) index(i int) Vector {
	return Vector{X: i % g.Size.X, Y: i % g.Size.Y}
}

func (g *Grid[T]) All() iter.Seq2[Vector, *T] {
	return func(yield func(Vector, *T) bool) {
		i := 0
		var v Vector
		for v.Y = 0; v.Y < g.Size.Y; v.Y++ {
			for v.X = 0; v.X < g.Size.X; v.X++ {
				if !yield(v, &g.Data[i]) {
					return
				}
				i++
			}
		}
	}
}

func (g *Grid[T]) Find(v T) iter.Seq2[Vector, *T] {
	return func(yield func(Vector, *T) bool) {
		for i := range g.Data {
			if g.Data[i] == v {
				if !yield(g.index(i), &g.Data[i]) {
					return
				}
			}
		}
	}
}

func (g *Grid[T]) PtrAt(p Vector) (r *T, ok bool) {
	if p.X < 0 || p.Y < 0 {
		return nil, false
	}
	if p.X >= g.Size.X || p.Y >= g.Size.Y {
		return nil, false
	}
	return &g.Data[p.Y*g.Size.X+p.X], true
}

func (g *Grid[T]) At(p Vector) (r T, ok bool) {
	if p.X < 0 || p.Y < 0 {
		return r, false
	}
	if p.X >= g.Size.X || p.Y >= g.Size.Y {
		return r, false
	}
	return g.Data[p.Y*g.Size.X+p.X], true
}

func (g *Grid[T]) MustAt(p Vector) T {
	r, ok := g.At(p)
	if !ok {
		Panicf("out of bounds %v", p)
	}
	return r
}

func (g *Grid[T]) Set(p Vector, r T) (ok bool) {
	if p.X < 0 || p.Y < 0 {
		return false
	}
	if p.X >= g.Size.X || p.Y >= g.Size.Y {
		return false
	}
	g.Data[p.Y*g.Size.X+p.X] = r
	return true
}

func (g *Grid[T]) MustSet(p Vector, r T) {
	if ok := g.Set(p, r); !ok {
		Panicf("out of bounds %v when setting %v", p, r)
	}
}

func (g *Grid[T]) Eq(other *Grid[T]) bool {
	if g.Size != other.Size {
		return false
	}
	if len(g.Data) != len(other.Data) {
		return false
	}

	for i := range g.Data {
		if g.Data[i] != other.Data[i] {
			return false
		}
	}

	return true
}

func (g *Grid[T]) String() string {
	var b strings.Builder
	i := 0
	var v Vector
	for v.Y = 0; v.Y < g.Size.Y; v.Y++ {
		for v.X = 0; v.X < g.Size.X; v.X++ {
			fmt.Fprintf(&b, "%v", g.Data[i])
			i++
		}
		fmt.Fprint(&b, "\n")
	}
	return b.String()
}
