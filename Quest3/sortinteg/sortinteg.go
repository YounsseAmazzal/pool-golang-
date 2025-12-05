package main

import (
	"fmt"
)

func SortIntegerTable(table []int) {
	n := len(table) - 1
	for a := 0; a <= n; a++ {
		for b := 0; b < n-a; b++ {
			if table[b] > table[b+1] {
				table[b], table[b+1] = table[b+1], table[b]
			}

		}

	}
}
func main() {
	s := []int{5, 4, 3, 2, 1, 0}
	SortIntegerTable(s)
	fmt.Println(s)
}
