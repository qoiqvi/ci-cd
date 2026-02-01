package calculator

import (
	"errors"
	"math"
)

var ErrDivisionByZero = errors.New("division by zero")
var ErrNegativeSquareRoot = errors.New("cannot calculate square root of negative number")

func Add(a, b float64) float64 {
	return a + b
}

func Subtract(a, b float64) float64 {
	return a - b
}

func Multiply(a, b float64) float64 {
	return a * b
}

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	return a / b, nil
}

func Power(base, exponent float64) float64 {
	return math.Pow(base, exponent)
}

func SquareRoot(a float64) (float64, error) {
	if a < 0 {
		return 0, ErrNegativeSquareRoot
	}
	return math.Sqrt(a), nil
}

func Abs(a float64) float64 {
	return math.Abs(a)
}

func Factorial(n int) (int, error) {
	if n < 0 {
		return 0, errors.New("factorial of negative number is undefined")
	}
	if n == 0 || n == 1 {
		return 1, nil
	}
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	return result, nil
}
