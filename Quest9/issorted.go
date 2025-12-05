package main

import (
	"fmt"
)

func f(a, b int) int {
	if a > b {
		return 1
	}
	if a < b {
		return -1
	}
	if a == b {
		return 0
	}
	return 0 // a is equal to b

}
func IsSorted(f func(a, b int) int, a []int) bool {
	n := len(a) - 1
	for i := 0; i < n; i++ {
		if f(a[i], a[i+1]) > 0 {
			return false
		}
	}
	return true
}

func main() {
	a1 := []int{0, 1, 2, 3, 4, 5}
	a2 := []int{0, 2, 1, 3}

	result1 := IsSorted(f, a1)
	result2 := IsSorted(f, a2)

	fmt.Println(result1)
	fmt.Println(result2)
}

//true
// false
