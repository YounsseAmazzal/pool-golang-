package main

import (
	"fmt"
)

func IsPrime(nb int) bool {
	if nb < 2 {
		return false
	}
	if nb == 2 || nb == 3 {
		return true
	}
	for i := 2; i < nb; i++ {
		if nb%i == 0 || nb%nb == 1 {
			return false
		}
	}
	return true
}
func FindPrevPrime(nb int) int {
	if nb == 1 {
		return 0
	}
	for i := nb; i > nb; i-- {
		if IsPrime(i) {
			fmt.Println(i)
		}
	}
	return 0 // This line is theoretically unreachable for n >= 2
}
func main() {
	fmt.Println(FindPrevPrime(5))
	fmt.Println(FindPrevPrime(4))
}

//$ go run .
//5
//3
