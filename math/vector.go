package geo

type Vector struct{ X, Y int }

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
