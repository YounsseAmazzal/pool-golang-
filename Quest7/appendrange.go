package main

import (
	"fmt"
)

func AppendRange(min, max int) []int {
	var newSlice []int
	for a := min; a <= max; a++ {
		if min >= max {
			return nil
		}
		newSlice = append(newSlice, a)
	}
	return newSlice
}
func main() {
	fmt.Println(AppendRange(5, 10))
	fmt.Println(AppendRange(10, 5))
}
