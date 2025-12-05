package main

import (
	"fmt"
)

func RockAndRoll(n int) string {
	if n%2 == 0 && n%3 == 0 {
		return "rock and roll"
	}
	if n%2 == 0 {
		return "rock"
	}
	if n%3 == 0 {
		return "roll"
	}
	if !(n%2 == 0 && n%3 == 0) {
		return "the number is not divisile"
	}

	if n < 0 {
		return " error: number is negative"
	}
	return "error: non divisible\n"
}
func main() {
	fmt.Println(RockAndRoll(4))
	fmt.Println(RockAndRoll(9))
	fmt.Println(RockAndRoll(6))
}

// $ go run . | cat -e
// rock$
// $
// roll$
// $
// rock and roll$
// $
