package math

import (
	"fmt"
	"math"
)

func ExampleSolve() {
	// Unknowns: x, y, z, w
	//   x + y = 4
	//   x - y = 2
	//   z + w = 5
	//   2x    = 6   (redundant)
	A := [][]float64{
		{1, 1, 0, 0},
		{1, -1, 0, 0},
		{0, 0, 1, 1},
		{2, 0, 0, 0},
	}
	b := []float64{4, 2, 5, 6}

	x, err := Solve(A, b, 0)
	if err != nil {
		fmt.Println(err)
		return
	}
	// Output: [3 1 NaN NaN]
	// x0 = 3
	// x1 = 1
	fmt.Println(x)
	for j, v := range x {
		if !math.IsNaN(v) {
			fmt.Printf("x%d = %g\n", j, v)
		}
	}
}
