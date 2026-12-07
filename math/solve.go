package math

import (
	"errors"
	"math"
)

func Solve(A [][]float64, b []float64, tol float64) ([]float64, error) {
	n, m := len(A), len(A[0])

	aug := make([][]float64, n)

	scale := 0.0
	for i := range A {
		aug[i] = make([]float64, m+1)
		copy(aug[i], A[i])
		aug[i][m] = b[i]
		for _, v := range aug[i] {
			scale = max(scale, math.Abs(v))
		}
	}
	if tol <= 0 {
		tol = 1e-10 * max(scale, 1)
	}

	// Gauss–Jordan with partial pivoting.
	var pivotCol []int
	r := 0
	for c := 0; c < m && r < n; c++ {
		pivot := r
		for i := r + 1; i < n; i++ {
			if math.Abs(aug[i][c]) > math.Abs(aug[pivot][c]) {
				pivot = i
			}
		}

		if math.Abs(aug[pivot][c]) <= tol {
			for i := r; i < n; i++ {
				aug[i][c] = 0
			}
			continue
		}

		aug[r], aug[pivot] = aug[pivot], aug[r]

		pivotValue := aug[r][c]
		for k := c; k <= m; k++ {
			aug[r][k] /= pivotValue
		}
		for i := range n {
			if i == r || aug[i][c] == 0 {
				continue
			}
			f := aug[i][c]
			for k := c; k <= m; k++ {
				aug[i][k] -= f * aug[r][k]
			}
			aug[i][c] = 0
		}
		pivotCol = append(pivotCol, c)
		r++
	}

	// Leftover rows read 0 = rhs.
	for i := r; i < n; i++ {
		if math.Abs(aug[i][m]) > tol {
			return nil, errors.New("inconsistent")
		}
	}

	isPivot := make([]bool, m)
	for _, c := range pivotCol {
		isPivot[c] = true
	}

	// Free variables stay NaN. A pivot variable is determined
	// iff its row doesn't involve any free variable.
	x := make([]float64, m)
	for k := range x {
		x[k] = math.NaN()
	}
	for i, c := range pivotCol {
		determined := true
		for f := range m {
			if !isPivot[f] && math.Abs(aug[i][f]) > tol {
				determined = false
				break
			}
		}
		if determined {
			x[c] = aug[i][m]
		}
	}
	return x, nil
}
