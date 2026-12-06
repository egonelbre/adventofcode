package main

import "testing"

type scenario struct {
	in  string
	exp Display
}

var inputs = []scenario{
	{"", 0},
	{"[9] [oct] [bksp]", 1},
	{"[9] [/2] [/2]", 2},
	{"[9] [/2]", 4},
	{"[9] [oct] [/2]", 5},
	{"[9] [*9] [bksp]", 8},
	{"[9]", 9},
	{"[9] [oct]", 11},
	{"[9] [oct] [oct]", 13},
	{"[9] [/2] [*9]", 36},
	{"[9] [*9] [/2]", 40},
	{"[9] [9] [/2]", 49},
	{"[9] [*9]", 81},
	{"[9] [*9] [1->9]", 89},
	{"[9] [9]", 99},
	{"[9] [oct] [9]", 119},
	{"[9] [*9] [oct]", 121},
	{"[9] [9] [oct]", 143},
	{"[9] [*9] [*9]", 729},
	{"[9] [*9] [9]", 819},
	{"[9] [9] [*9]", 891},
	{"[9] [9] [9]", 999},
	{"[1] [1] [1] [1->9]", 999},
	{"[0->9]", 9},
	{"[1] [0] [0->9]", 19},
}

func TestButtons(t *testing.T) {
	for _, input := range inputs {
		t.Run(input.in, func(t *testing.T) {
			buttons := ParseButtons(input.in)
			display := Display(0)
			for _, btn := range buttons {
				display = btn.Apply(display)
			}
			if display != input.exp {
				t.Errorf("wrong result %v, expected %v", display, input.exp)
			}
		})
	}
}
