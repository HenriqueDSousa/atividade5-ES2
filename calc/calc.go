package calc

import (
    "errors"
    "math"
)

func Sum(a, b float64) float64 {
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
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

func Pow(a, b float64) float64 {
    return math.Pow(a, b)
}

func Sqrt(a float64) (float64, error) {
    if a < 0 {
        return 0, errors.New("square root of negative number")
    }
    return math.Sqrt(a), nil
}

func Mean(values []float64) (float64, error) {
    if len(values) == 0 {
        return 0, errors.New("mean of empty slice")
    }
    var sum float64
    for _, v := range values {
        sum += v
    }
    return sum / float64(len(values)), nil
}
