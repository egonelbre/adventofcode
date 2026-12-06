package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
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
		fmt.Println("# ", infile)

		for _, line := range slurpLines(infile) {
			fmt.Println("3x", process1(line))
			fmt.Println("ex", process2(line))
		}
	}
}

func process1(line string) int {
	buttons := ParseButtons(line)

	unique := map[Display]struct{}{}

	apply := func(b Button, display Display) Display {
		result := b.Apply(display)
		unique[result] = struct{}{}
		return result
	}

	for _, a := range buttons {
		alpha := apply(a, 0)
		for _, b := range buttons {
			beta := apply(b, alpha)
			for _, c := range buttons {
				gamma := apply(c, beta)
				_ = gamma
			}
		}
	}

	total := Display(0)
	for v := range unique {
		total += v
	}

	return int(total)
}

type Set map[Display]struct{}

func process2(line string) int {
	buttons := ParseButtons(line)

	processed := Set{}
	unprocessed := Set{}

	take := func(v Set) (Display, bool) {
		for k := range v {
			delete(v, k)
			return k, true
		}
		return 0, false
	}

	unprocessed[0] = struct{}{}
	for {
		todo, ok := take(unprocessed)
		if !ok {
			break
		}

		processed[todo] = struct{}{}
		for _, b := range buttons {
			result := b.Apply(todo)
			if result >= 10000 {
				continue
			}

			if _, ok := processed[result]; ok {
				continue
			}

			unprocessed[result] = struct{}{}
		}
	}

	total := Display(0)
	for v := range processed {
		total += v
	}

	return int(total)
}

type Display = int64

type Button interface {
	Apply(Display) Display
}

type (
	Type      struct{ Value int64 }
	Mul       struct{ Value int64 }
	Div       struct{ Value int64 }
	Replace   struct{ Match, Replace int64 }
	Octal     struct{}
	Backspace struct{}
)

func (op *Type) Apply(display Display) Display {
	return display*10 + op.Value
}

func (op *Mul) Apply(display Display) Display {
	return display * op.Value
}

func (op *Div) Apply(display Display) Display {
	return display / op.Value
}

func (op *Replace) Apply(display Display) Display {
	var buffer [24]byte

	if display == 0 {
		if op.Match == 0 {
			return op.Replace
		} else {
			return 0
		}
	}

	n := 0
	for display > 0 {
		digit := display % 10
		display /= 10
		if digit == op.Match {
			buffer[n] = byte(op.Replace)
		} else {
			buffer[n] = byte(digit)
		}
		n++
	}

	next := int64(0)
	for k := n - 1; k >= 0; k-- {
		next = next*10 + int64(buffer[k])
	}

	return next
}

func (op *Octal) Apply(display Display) Display {
	var buffer [24]byte

	n := 0
	for display > 0 {
		digit := display % 8
		display /= 8
		buffer[n] = byte(digit)
		n++
	}

	next := int64(0)
	for k := n - 1; k >= 0; k-- {
		next = next*10 + int64(buffer[k])
	}

	return next
}

func (op *Backspace) Apply(display Display) Display {
	return display / 10
}

func ParseButtons(line string) []Button {
	xs := []Button{}
	for button := range strings.SplitSeq(line, " ") {
		if button == "" {
			continue
		}
		btn := ParseButton(button)
		xs = append(xs, btn)
	}
	return xs
}

func ParseButton(button string) Button {
	button = button[1 : len(button)-1]
	switch button {
	case "oct":
		return &Octal{}
	case "bksp":
		return &Backspace{}
	}

	if value, ok := strings.CutPrefix(button, "*"); ok {
		return &Mul{Value: int64(must.Do(strconv.Atoi(value)))}
	} else if value, ok := strings.CutPrefix(button, "/"); ok {
		return &Div{Value: int64(must.Do(strconv.Atoi(value)))}
	} else if match, replace, ok := strings.Cut(button, "->"); ok {
		return &Replace{
			Match:   int64(must.Do(strconv.Atoi(match))),
			Replace: int64(must.Do(strconv.Atoi(replace))),
		}
	} else {
		return &Type{
			Value: int64(must.Do(strconv.Atoi(button))),
		}
	}
}

func slurpLines(file string) []string {
	xs := []string{}
	input := must.Do(os.ReadFile(file))
	for line := range strings.Lines(string(input)) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		xs = append(xs, line)
	}
	return xs
}
