package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/HenriqueDSousa/atividade5-ES2/calc"
)

func usage() {
	fmt.Println("Usage:")
	fmt.Println("  calc <op> <num1> [num2 ...]")
	fmt.Println("Operations:")
	fmt.Println("  sum     - sum numbers")
	fmt.Println("  sub     - subtract numbers (left-associative)")
	fmt.Println("  mul     - multiply numbers")
	fmt.Println("  div     - divide numbers (left-associative)")
	fmt.Println("  pow     - power: pow base exponent (two args)")
	fmt.Println("  sqrt    - square root (one arg)")
	fmt.Println("  mean    - mean of numbers")
	os.Exit(1)
}

func toFloats(args []string) ([]float64, error) {
	vals := make([]float64, 0, len(args))
	for _, s := range args {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, err
		}
		vals = append(vals, v)
	}
	return vals, nil
}

func main() {
	if len(os.Args) < 3 {
		usage()
	}

	op := os.Args[1]
	args := os.Args[2:]

	vals, err := toFloats(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid number: %v\n", err)
		os.Exit(1)
	}

	switch op {
	case "sum":
		var res float64
		for _, v := range vals {
			res = calc.Sum(res, v)
		}
		fmt.Println(res)

	case "sub":
		if len(vals) < 1 {
			usage()
		}
		res := vals[0]
		for i := 1; i < len(vals); i++ {
			res = calc.Subtract(res, vals[i])
		}
		fmt.Println(res)

	case "mul", "multiply":
		if len(vals) < 1 {
			usage()
		}
		res := 1.0
		for _, v := range vals {
			res = calc.Multiply(res, v)
		}
		fmt.Println(res)

	case "div":
		if len(vals) < 2 {
			usage()
		}
		res := vals[0]
		for i := 1; i < len(vals); i++ {
			var e error
			res, e = calc.Divide(res, vals[i])
			if e != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", e)
				os.Exit(1)
			}
		}
		fmt.Println(res)

	case "pow":
		if len(vals) != 2 {
			usage()
		}
		fmt.Println(calc.Pow(vals[0], vals[1]))

	case "sqrt":
		if len(vals) != 1 {
			usage()
		}
		r, e := calc.Sqrt(vals[0])
		if e != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", e)
			os.Exit(1)
		}
		fmt.Println(r)

	case "mean":
		if len(vals) < 1 {
			usage()
		}
		m, e := calc.Mean(vals)
		if e != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", e)
			os.Exit(1)
		}
		fmt.Println(m)

	default:
		usage()
	}
}
