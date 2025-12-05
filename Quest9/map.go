package main

import (
	"fmt"
)

func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 || n == 3 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	for i := 2; i < n; i++ {
		if n%i == 0 || n%n == 1 {
			return false
		}
	}
	return true
}
func Map(f func(int) bool, a []int) []bool {
	result := make([]bool, len(a))
	for i, val := range a {
		result[i] = f(val)
	}
	return result
}
func main() {
	a := []int{1, 2, 3, 4, 5, 6}
	result := Map(IsPrime, a)
	fmt.Println(result)
}

//input [false true true false true false]
