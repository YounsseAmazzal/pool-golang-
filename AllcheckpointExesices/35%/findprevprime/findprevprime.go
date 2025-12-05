package main

import (
	"fmt"
)

func IsPrime(nb int) bool {
	if nb == 2 || nb == 3 {
		return true
	}
	for i := 2; i < nb; i++ {
		if nb%i == 0 {
			return false
		}
	}
	return true
}

func FindPrevPrime(nb int) int {
	if nb <= 1 {
		return 0
	}
	if nb == 2 || nb == 3 {
		return nb
	}
	for i := nb; i >= 3; i-- {
		if IsPrime(i) {
			return i
		}

	}
	return 0

}
func main() {
	fmt.Println(FindPrevPrime(5))
	fmt.Println(FindPrevPrime(4))
}

// 5
// 3
