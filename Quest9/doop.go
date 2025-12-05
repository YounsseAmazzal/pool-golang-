package main

import (
	"fmt"
	"os"
)

func atoi(str string) int {
	result, sign := 0, 1
	if len(str) == 0 {
		return 0
	}
	if str[0] == '-' {
		sign = -1
		str = str[1:]
	} else if str[0] == '+' {
		str = str[1:]
	}
	for _, char := range str {
		result = result*10 + int(char-'0')
	}
	return result * sign
}

func apply(f func(int, int) int, a int, b int) int {
	return f(a, b)
}

func plus(a, b int) int {
	return a + b
}

func minus(a, b int) int {
	return a - b
}

func times(a, b int) int {
	return a * b
}

func mod(a, b int) int {
	return a % b
}

func div(a, b int) int {
	return a / b
}

func main() {
	arguments := os.Args[1:]

	if len(arguments) != 3 {
		return // if the len not enaugh
	}

	sign := 0
	switch arguments[1] {
	case "+":
		sign = 0
	case "-":
		sign = 1
	case "*":
		sign = 2
	case "/":
		sign = 3
	case "%":
		sign = 4
	default:
		return // if the calcul not wor
	}

	// check the number of argement
	for i, op := range arguments[0] {
		if (op >= '0' && op <= '9') || (i == 0 && op == '-') {
			continue
		} else {
			return // if the first num not valid
		}
	}

	for i, op := range arguments[2] {
		if (op >= '0' && op <= '9') || (i == 0 && op == '-') {
			continue
		} else {
			return // if the secand no valid
		}
	}

	// convert string to int
	number1 := atoi(arguments[0])
	number2 := atoi(arguments[2])

	// check div by 0
	if number2 == 0 && (arguments[1] == "/" || arguments[1] == "%") {
		if arguments[1] == "/" {
			fmt.Println("No division by 0")
		} else if arguments[1] == "%" {
			fmt.Println("No modulo by 0")
		}
		return
	}

	arrayOfFunctions := []func(int, int) int{plus, minus, times, div, mod}
	result := apply(arrayOfFunctions[sign], number1, number2)
	fmt.Println(result)
}

//$ go run .
// $ go run . 1 + 1 | cat -e
// 2
// $
// $ go run . hello + 1
// $ go run . 1 p 1
// $ go run . 1 / 0 | cat -e
// No division by 0
// $
// $ go run . 1 % 0 | cat -e
// No modulo by 0
// $
// $

// $ go run . -9223372036854775809 - 3
// $ go run . 9223372036854775807 "*" 3
// $ go run . 1 "*" 1
// 1
// $ go run . 1 "*" -1
// -1
// $
