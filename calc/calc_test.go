package calc

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) <= 1e-9
}

func TestSum(t *testing.T) {
	got := Sum(2, 3)
	want := 5.0
	if got != want {
		t.Fatalf("Sum(2,3) = %v; want %v", got, want)
	}
}

func TestDivideIntegers(t *testing.T) {
	got, err := Divide(10, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := 5.0
	if !almostEqual(got, want) {
		t.Fatalf("Divide(10,2) = %v; want %v", got, want)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := Divide(1, 0)
	if err == nil {
		t.Fatalf("expected error for division by zero, got nil")
	}
}

func TestPowNegativeExponent(t *testing.T) {
	got := Pow(2, -3)
	want := 0.125 // 1/8
	if !almostEqual(got, want) {
		t.Fatalf("Pow(2,-3) = %v; want %v", got, want)
	}
}

func TestMeanEmptyList(t *testing.T) {
	_, err := Mean([]float64{})
	if err == nil {
		t.Fatalf("expected error for mean of empty slice, got nil")
	}
}

func TestSqrtAndMultiply(t *testing.T) {
	s, err := Sqrt(16)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !almostEqual(s, 4) {
		t.Fatalf("Sqrt(16) = %v; want 4", s)
	}

	m := Multiply(3, 7)
	if m != 21 {
		t.Fatalf("Multiply(3,7) = %v; want 21", m)
	}
}
