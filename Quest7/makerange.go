package main

import (
	"fmt"
)

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	size := max - min
	newSlice := make([]int, size)
	for a := 0; a < size; a++ {
		newSlice[a] = min + a
	}
	return newSlice
}
func main() {
	fmt.Println(MakeRange(5, 10))
	fmt.Println(MakeRange(10, 5))
}
