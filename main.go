package main

import (
	"fmt"

	"github.com/citraqs/calculator/calculator"
)

func main() {
	fmt.Println("Calculator Demo")
	fmt.Println("================")

	// Addition
	result := calculator.Add(10, 5)
	fmt.Printf("10 + 5 = %.2f\n", result)

	// Subtraction
	result = calculator.Subtract(10, 5)
	fmt.Printf("10 - 5 = %.2f\n", result)

	// Multiplication
	result = calculator.Multiply(10, 5)
	fmt.Printf("10 * 5 = %.2f\n", result)

	// Division
	divResult, err := calculator.Divide(10, 5)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("10 / 5 = %.2f\n", divResult)
	}

	// Power
	result = calculator.Power(2, 8)
	fmt.Printf("2 ^ 8 = %.2f\n", result)

	// Square Root
	sqrtResult, err := calculator.SquareRoot(144)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("sqrt(144) = %.2f\n", sqrtResult)
	}

	// Absolute Value
	result = calculator.Abs(-42)
	fmt.Printf("abs(-42) = %.2f\n", result)

	// Factorial
	factResult, err := calculator.Factorial(6)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("6! = %d\n", factResult)
	}
}
