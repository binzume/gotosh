package main

import (
	"fmt"
	"math"
)

// Implements math.Hypot for ordinary finite values.
func GOTOSH_FUNC_math_Hypot(x, y float64) float64 {
	return math.Sqrt(x*x + y*y)
}

type Vector2 struct {
	X float64
	Y float64
}

func (v Vector2) Len() float64 {
	return math.Hypot(v.X, v.Y)
}

func (v Vector2) Dot(v2 Vector2) float64 {
	return v.X*v2.X + v.Y*v2.Y
}

func (v Vector2) Normalized() Vector2 {
	l := v.Len()
	return Vector2{v.X / l, v.Y / l}
}

func main() {
	fmt.Println("=== Floating-point arithmetic ===")
	x := 1.5
	square := x * x
	fmt.Printf("x = %.2f\n", x)
	fmt.Printf("x * x = %.2f\n", square)
	fmt.Printf("x * x * 2.5 * 3 = %.2f\n", square*2.5*3)
	fmt.Printf("int(x * x) = %d\n", int(square))

	fmt.Println("\n=== Floating-point assignment operators ===")
	f := 1.4
	fmt.Printf("f = %.10f\n", f)
	f += 10
	fmt.Printf("f += 10 -> %.10f\n", f)
	f *= 10
	fmt.Printf("f *= 10 -> %.10f\n", f)
	f -= 10
	fmt.Printf("f -= 10 -> %.10f\n", f)
	f /= 10
	fmt.Printf("f /= 10 -> %.10f\n", f)

	fmt.Println("\n=== Constants ===")
	fmt.Printf("Pi = %.10f\n", math.Pi)
	fmt.Printf("E  = %.10f\n", math.E)

	fmt.Println("\n=== Roots, powers, rounding, and bounds ===")
	fmt.Printf("Sqrt(9) = %.10f\n", math.Sqrt(9))
	fmt.Printf("Pow(2, 10) = %.10f\n", math.Pow(2, 10))
	fmt.Printf("Exp(1) = %.10f\n", math.Exp(1))
	fmt.Printf("Abs(-2.75) = %.10f\n", math.Abs(-2.75))
	fmt.Printf("Ceil(2.25) = %.10f\n", math.Ceil(2.25))
	fmt.Printf("Floor(-2.25) = %.10f\n", math.Floor(-2.25))
	fmt.Printf("Trunc(-2.25) = %.10f\n", math.Trunc(-2.25))
	fmt.Printf("Round(2.5) = %.10f\n", math.Round(2.5))
	fmt.Printf("Mod(7.5, 2) = %.10f\n", math.Mod(7.5, 2))
	fmt.Printf("Min(3.5, -2.25) = %.10f\n", math.Min(3.5, -2.25))
	fmt.Printf("Max(3.5, -2.25) = %.10f\n", math.Max(3.5, -2.25))

	fmt.Println("\n=== Logarithms ===")
	fmt.Printf("Log(E) = %.10f\n", math.Log(math.E))
	fmt.Printf("Log2(8) = %.10f\n", math.Log2(8))
	fmt.Printf("Log10(1000) = %.10f\n", math.Log10(1000))

	fmt.Println("\n=== Trigonometry (radians) ===")
	fmt.Printf("Sin(Pi/6) = %.10f\n", math.Sin(math.Pi/6))
	fmt.Printf("Cos(Pi/6) = %.10f\n", math.Cos(math.Pi/6))
	fmt.Printf("Tan(Pi/6) = %.10f\n", math.Tan(math.Pi/6))
	fmt.Printf("Asin(0.5) = %.10f\n", math.Asin(0.5))
	fmt.Printf("Acos(0.5) = %.10f\n", math.Acos(0.5))
	fmt.Printf("Atan(1) = %.10f\n", math.Atan(1))
	fmt.Printf("Atan2(y=1, x=1) = %.10f\n", math.Atan2(1, 1))

	fmt.Println("\n=== Special values ===")
	if math.IsNaN(math.NaN()) {
		fmt.Println("IsNaN(NaN()) = true")
	} else {
		fmt.Println("IsNaN(NaN()) = false")
	}
	fmt.Println("Inf(1) =", math.Inf(1))
	fmt.Println("Inf(-1) =", math.Inf(-1))

	fmt.Println("\n=== Hyperbolic functions ===")
	fmt.Printf("Sinh(1) = %.10f\n", math.Sinh(1))
	fmt.Printf("Cosh(1) = %.10f\n", math.Cosh(1))
	fmt.Printf("Tanh(1) = %.10f\n", math.Tanh(1))

	fmt.Println("\n=== Vector2 methods ===")
	v := Vector2{3, 4}
	fmt.Printf("v = (%.1f, %.1f)\n", v.X, v.Y)
	fmt.Printf("Length(v) = %.10f\n", v.Len())
	fmt.Printf("Dot(v, (4, -3)) = %.10f\n", v.Dot(Vector2{4, -3}))
	n := v.Normalized()
	fmt.Printf("Normalized(v) = (%.10f, %.10f)\n", n.X, n.Y)
}
