package main

import (
	"cmp"
	"flag"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	. "github.com/egonelbre/adventofcode/math"
	"github.com/egonelbre/adventofcode/must"
)

func main() {
	flag.Parse()

	for _, infile := range flag.Args() {
		fmt.Println("# ", infile)
		reg := ParseRegistry(string(must.Do(os.ReadFile(infile))))
		rules := reg.SimplifyRules()

		s, founds := reg.Cache["SHOVEL"]
		fmt.Println("SHOVEL", s, founds)

		SolveRules(reg, rules)
	}
}

func SolveRules(reg *Registry, rules []*Rule) {
	index := map[string]int{}

	assign := func(name Location) {
		if _, ok := index[name]; ok {
			return
		}
		index[name] = len(index)
	}

	for _, rule := range rules {
		assign(rule.For)
		switch op := rule.Op.(type) {
		case *At:
		case *Offset:
			assign(op.From)
		case *Between:
			assign(op.X)
			assign(op.Y)
		}
	}

	mx := make([][]float64, len(rules))
	bx := make([]float64, len(rules))

	my := make([][]float64, len(rules))
	by := make([]float64, len(rules))

	for i, rule := range rules {
		mx[i] = make([]float64, len(index))
		my[i] = make([]float64, len(index))

		switch op := rule.Op.(type) {
		case *At:
			mx[i][index[rule.For]] = 1
			my[i][index[rule.For]] = 1

			bx[i] = float64(op.Pos.X)
			by[i] = float64(op.Pos.Y)
		case *Offset:
			mx[i][index[rule.For]] = 1
			my[i][index[rule.For]] = 1

			mx[i][index[op.From]] = -1
			my[i][index[op.From]] = -1

			bx[i] = float64(op.By.X)
			by[i] = float64(op.By.Y)
		case *Between:
			mx[i][index[rule.For]] = 2
			my[i][index[rule.For]] = 2

			mx[i][index[op.X]] = -1
			my[i][index[op.X]] = -1

			mx[i][index[op.Y]] = -1
			my[i][index[op.Y]] = -1
		}
	}

	for loc, at := range reg.Cache {
		if i, ok := index[loc]; ok {
			k := len(mx)
			mx = append(mx, make([]float64, len(index)))
			my = append(my, make([]float64, len(index)))

			mx[k][i] = 1
			my[k][i] = 1

			bx = append(bx, float64(at.X))
			by = append(by, float64(at.Y))
		}
	}

	rx, errx := Solve(mx, bx, 0.001)
	ry, erry := Solve(my, by, 0.001)

	fmt.Println("X.x", rx[index["X"]], errx)
	fmt.Println("X.y", ry[index["X"]], erry)
}

func ParseRegistry(data string) *Registry {
	reg := &Registry{
		Canonical: map[Location]Location{},
		Locations: map[Location]struct{}{},
		Cache:     map[Location]Vector{},
		Rules:     map[Location][]Op{},
	}

	rxAt := regexp.MustCompile(`^(\w+) is at (\d+),(\d+)$`)
	rxOffset := regexp.MustCompile(`^(\w+) is \+?(-?\d+),\+?(-?\d+) from (\w+)$`)
	rxBetween := regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)

	for line := range strings.Lines(data) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var a, b, c Location
		var v Vector
		switch {
		case Match(rxAt, line, &a, &v.X, &v.Y):
			reg.AddRule(a, &At{Pos: v})
			reg.Locations[a] = struct{}{}
		case Match(rxOffset, line, &a, &v.X, &v.Y, &b):
			reg.AddRule(a, &Offset{From: b, By: v})
			reg.Locations[a] = struct{}{}
			reg.Locations[b] = struct{}{}
		case Match(rxBetween, line, &a, &b, &c):
			if b > c {
				b, c = c, b
			}
			reg.AddRule(a, &Between{X: b, Y: c})
			reg.Locations[a] = struct{}{}
			reg.Locations[b] = struct{}{}
			reg.Locations[c] = struct{}{}
		default:
			panic(fmt.Sprintf("did not match any pattern %q", line))
		}
	}

	return reg
}

type Registry struct {
	Canonical map[Location]Location
	Locations map[Location]struct{}
	Cache     map[Location]Vector
	Rules     map[Location][]Op
}

func (reg *Registry) AddRule(loc Location, rule Op) {
	reg.Rules[loc] = append(reg.Rules[loc], rule)
}

type Location = string

type Op interface {
	Canon(canon map[Location]Location) bool
	Eq(other Op) bool
}

type At struct {
	Pos Vector
}

func (op *At) Eq(other Op) bool {
	x, ok := other.(*At)
	if !ok {
		return false
	}
	return *op == *x
}

func (op *At) Canon(canon map[Location]Location) bool {
	return false
}

type Offset struct {
	From Location
	By   Vector
}

func (op *Offset) Eq(other Op) bool {
	x, ok := other.(*Offset)
	if !ok {
		return false
	}
	return *op == *x
}

func (op *Offset) Canon(canon map[Location]Location) bool {
	if c, ok := canon[op.From]; ok && op.From != c {
		op.From = c
		return true
	}
	return false
}

type Between struct {
	X, Y Location
}

func (op *Between) Eq(other Op) bool {
	x, ok := other.(*Between)
	if !ok {
		return false
	}
	return *op == *x
}

func (op *Between) Canon(canon map[Location]Location) (changed bool) {
	if c, ok := canon[op.X]; ok && op.X != c {
		op.X = c
		changed = true
	}
	if c, ok := canon[op.Y]; ok && op.Y != c {
		op.Y = c
		changed = true
	}
	if op.X > op.Y {
		op.X, op.Y = op.Y, op.X
	}
	return changed
}

func (reg *Registry) Set(loc Location, at Vector) {
	if v, exists := reg.Cache[loc]; exists {
		if v != at {
			panic(fmt.Sprintf("conflict for %q tried to set %v, but was %v", loc, at, v))
		}
	}
	reg.Cache[loc] = at
}

type Rule struct {
	For Location
	Op  Op
}

func (reg *Registry) Canon(name Location) Location {
	for {
		next, ok := reg.Canonical[name]
		if !ok {
			panic("canonical missing for " + name)
		}
		if next == name {
			return next
		}
		name = next
	}
}

func (reg *Registry) SimplifyRules() []*Rule {
	rules := []*Rule{}

	// serialize rules
	for loc, ops := range reg.Rules {
		for _, op := range ops {
			rules = append(rules, &Rule{For: loc, Op: op})
		}
	}

	// resolve equalities and canonical naming
	for loc := range reg.Locations {
		reg.Canonical[loc] = loc
	}

	// make a, b equal and assign their canonical form
	equalize := func(a, b Location) {
		lowest := Min(a, b)

		lower := map[Location]Location{
			a: lowest,
			b: lowest,
		}
		for _, rule := range rules {
			if rule.For == a || rule.For == b {
				rule.For = lowest
			}
			rule.Op.Canon(lower)
		}

		reg.Canonical[a] = lowest
		reg.Canonical[b] = lowest
	}

	for {
		found := 0

		PairsRules(rules, func(a *Rule, q *Between, b *Rule, r *Between) {
			if a.For != b.For {
				if *q == *r {
					equalize(a.For, b.For)
					found++
				}
				return
			}

			switch {
			case q.X == r.X:
				equalize(q.Y, r.Y)
				found++
			case q.X == r.Y:
				equalize(q.Y, r.X)
				found++
			case q.Y == r.X:
				equalize(q.X, r.Y)
				found++
			case q.Y == r.Y:
				equalize(q.X, r.X)
				found++
			}
		})

		PairsRules(rules, func(a *Rule, q *Offset, b *Rule, r *Offset) {
			if a.For != b.For {
				if *q == *r {
					equalize(a.For, b.For)
					found++
				}
				return
			}

			if q.By == r.By {
				equalize(q.From, r.From)
				found++
			}
		})

		if found == 0 {
			break
		}

		// delete duplicate rules
		for i, rule := range rules {
			for k := len(rules) - 1; k > i; k-- {
				if rule.Eq(rules[k]) {
					rules = slices.Delete(rules, k, k+1)
				}
			}
		}
	}

	// sort by name
	slices.SortFunc(rules, func(a, b *Rule) int {
		return cmp.Or(cmp.Compare(a.For, b.For))
	})

	for {
		toremove := []int{}
		for i, rule := range rules {
			switch op := rule.Op.(type) {
			case *At:
				reg.Cache[rule.For] = op.Pos
				toremove = append(toremove, i)
			case *Offset:
				if t, ok := reg.Cache[op.From]; ok {
					reg.Set(rule.For, t.Add(op.By))
					toremove = append(toremove, i)
				} else if t, ok := reg.Cache[rule.For]; ok {
					reg.Set(op.From, t.Sub(op.By))
					toremove = append(toremove, i)
				}
			case *Between:
				a, oka := reg.Cache[rule.For]
				x, okx := reg.Cache[op.X]
				y, oky := reg.Cache[op.Y]

				switch {
				case okx && oky:
					reg.Set(rule.For, x.Add(y).Div(2))
					toremove = append(toremove, i)

				case oka && okx: // ?? questionable
					reg.Set(op.Y, a.Add(a).Sub(x))
					toremove = append(toremove, i)

				case oka && oky: // ?? questionable
					reg.Set(op.X, a.Add(a).Sub(y))
					toremove = append(toremove, i)
				}
			}
		}

		slices.Reverse(toremove)
		for _, idx := range toremove {
			rules = slices.Delete(rules, idx, idx+1)
		}

		if len(toremove) == 0 {
			return rules
		}
	}
}

func Pairs[T any](ops []Op, fn func(a, b T)) {
	for i, a := range ops[:len(ops)-1] {
		if a, ok := a.(T); ok {
			for k, b := range ops {
				if i == k {
					continue
				}
				if b, ok := b.(T); ok {
					fn(a, b)
				}
			}
		}
	}
}

func PairsRules[T any](rules []*Rule, fn func(a *Rule, aop T, b *Rule, bop T)) {
	for i, a := range rules[:len(rules)-1] {
		if aop, ok := a.Op.(T); ok {
			for k, b := range rules {
				if i == k {
					continue
				}
				if bop, ok := b.Op.(T); ok {
					fn(a, aop, b, bop)
				}
			}
		}
	}
}

func (reg *Registry) RuleString(rule *Rule) string {
	exists := func(loc Location) string {
		if _, ok := reg.Cache[loc]; ok {
			return "!"
		}
		return ""
	}
	switch op := rule.Op.(type) {
	case *At:
		return fmt.Sprintf(
			"%v%v = %v",
			rule.For, exists(rule.For),
			op.Pos,
		)
	case *Offset:
		return fmt.Sprintf(
			"%v%v = %v%v + %v",
			rule.For, exists(rule.For),
			op.From, exists(op.From),
			op.By,
		)
	case *Between:
		return fmt.Sprintf(
			"%v%v = (%v%v + %v%v)/2",
			rule.For, exists(rule.For),
			op.X, exists(op.X),
			op.Y, exists(op.Y),
		)
	}
	return ""
}

func (rule *Rule) Eq(other *Rule) bool {
	return rule.For == other.For && rule.Op.Eq(other.Op)
}

func (rule *Rule) String() string {
	switch op := rule.Op.(type) {
	case *At:
		return fmt.Sprintf("%v = %v", rule.For, op.Pos)
	case *Offset:
		return fmt.Sprintf("%v = %v + %v", rule.For, op.From, op.By)
	case *Between:
		return fmt.Sprintf("%v = (%v + %v)/2", rule.For, op.X, op.Y)
	}
	return ""
}

func Min(a, b Location) Location {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	// preserve X
	if a == "X" || b == "X" {
		return "X"
	}
	if a < b {
		return a
	}
	return b
}
