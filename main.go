package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width float64
	Height float64
}

func (r *Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}
func (r *Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c *Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c *Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Square struct {
	Side float64
}

func (s *Square) Area() float64 {
	return s.Side * s.Side
}

func (s *Square) Perimeter() float64 {
	return 4 * s.Side
}

func Describe(sh Shape) string {
	return fmt.Sprintf("Площадь: %.2f, Периметр: %.2f", sh.Area(), sh.Perimeter())
}

func main() {
	shapes := []Shape{
		&Rectangle{Width: 2, Height: 3},
		&Circle{Radius: 5},
		&Square{Side: 4},
	}

	for _, sh := range shapes {
		fmt.Println(Describe(sh))
	}
}
