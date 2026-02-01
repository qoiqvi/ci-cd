package calculator

import (
	"math"
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"positive numbers", 2, 3, 5},
		{"negative numbers", -2, -3, -5},
		{"mixed numbers", -2, 3, 1},
		{"zero", 0, 5, 5},
		{"decimals", 1.5, 2.5, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Add(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Add(%v, %v) = %v; want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestSubtract(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"positive numbers", 5, 3, 2},
		{"negative result", 3, 5, -2},
		{"negative numbers", -2, -3, 1},
		{"zero", 5, 0, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Subtract(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Subtract(%v, %v) = %v; want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestMultiply(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"positive numbers", 2, 3, 6},
		{"negative numbers", -2, -3, 6},
		{"mixed numbers", -2, 3, -6},
		{"zero", 5, 0, 0},
		{"one", 5, 1, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Multiply(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Multiply(%v, %v) = %v; want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestDivide(t *testing.T) {
	t.Run("normal division", func(t *testing.T) {
		result, err := Divide(6, 2)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if result != 3 {
			t.Errorf("Divide(6, 2) = %v; want 3", result)
		}
	})

	t.Run("division by zero", func(t *testing.T) {
		_, err := Divide(6, 0)
		if err != ErrDivisionByZero {
			t.Errorf("expected ErrDivisionByZero, got %v", err)
		}
	})

	t.Run("decimal result", func(t *testing.T) {
		result, err := Divide(5, 2)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if result != 2.5 {
			t.Errorf("Divide(5, 2) = %v; want 2.5", result)
		}
	})
}

func TestPower(t *testing.T) {
	tests := []struct {
		name     string
		base     float64
		exp      float64
		expected float64
	}{
		{"square", 2, 2, 4},
		{"cube", 2, 3, 8},
		{"power of zero", 5, 0, 1},
		{"zero base", 0, 5, 0},
		{"negative exponent", 2, -1, 0.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Power(tt.base, tt.exp)
			if result != tt.expected {
				t.Errorf("Power(%v, %v) = %v; want %v", tt.base, tt.exp, result, tt.expected)
			}
		})
	}
}

func TestSquareRoot(t *testing.T) {
	t.Run("positive number", func(t *testing.T) {
		result, err := SquareRoot(16)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if result != 4 {
			t.Errorf("SquareRoot(16) = %v; want 4", result)
		}
	})

	t.Run("zero", func(t *testing.T) {
		result, err := SquareRoot(0)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if result != 0 {
			t.Errorf("SquareRoot(0) = %v; want 0", result)
		}
	})

	t.Run("negative number", func(t *testing.T) {
		_, err := SquareRoot(-4)
		if err != ErrNegativeSquareRoot {
			t.Errorf("expected ErrNegativeSquareRoot, got %v", err)
		}
	})

	t.Run("decimal", func(t *testing.T) {
		result, err := SquareRoot(2)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		expected := math.Sqrt(2)
		if result != expected {
			t.Errorf("SquareRoot(2) = %v; want %v", result, expected)
		}
	})
}

func TestAbs(t *testing.T) {
	tests := []struct {
		name     string
		a        float64
		expected float64
	}{
		{"positive", 5, 5},
		{"negative", -5, 5},
		{"zero", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Abs(tt.a)
			if result != tt.expected {
				t.Errorf("Abs(%v) = %v; want %v", tt.a, result, tt.expected)
			}
		})
	}
}

func TestFactorial(t *testing.T) {
	t.Run("factorial of 0", func(t *testing.T) {
		result, err := Factorial(0)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if result != 1 {
			t.Errorf("Factorial(0) = %v; want 1", result)
		}
	})

	t.Run("factorial of 5", func(t *testing.T) {
		result, err := Factorial(5)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if result != 120 {
			t.Errorf("Factorial(5) = %v; want 120", result)
		}
	})

	t.Run("negative number", func(t *testing.T) {
		_, err := Factorial(-1)
		if err == nil {
			t.Error("expected error for negative number")
		}
	})
}
