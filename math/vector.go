package math

import "fmt"

type Vector struct{ X, Y int }

func (a Vector) Add(b Vector) Vector {
	return Vector{a.X + b.X, a.Y + b.Y}
}

func (a Vector) Mul(b Vector) Vector {
	return Vector{a.X * b.X, a.Y * b.Y}
}

func (a Vector) Neg() Vector {
	return Vector{-a.X, -a.Y}
}

func (a Vector) Div(v int) Vector {
	return Vector{a.X / v, a.Y / v}
}

func (a Vector) Sub(b Vector) Vector {
	return Vector{a.X - b.X, a.Y - b.Y}
}

func (a Vector) Swap() Vector {
	return Vector{X: a.Y, Y: a.X}
}

func (a Vector) String() string {
	return fmt.Sprintf("{%v,%v}", a.X, a.Y)
}
