package main

import (
	"fmt"
)

func Compare(a, b string) int {
	if a > b {
		return 1
	}
	if a < b {
		return -1
	}
	if a == b {
		return 0
	}
	return 0
}
func AdvancedSortWordArr(a []string, f func(a, b string) int) {
	// Implementing selection sort
	for i := 0; i < len(a); i++ {
		minindex := i
		// Search for the smallest element in the unsorted portion of the array
		for j := i + 1; j < len(a); j++ {
			if f(a[j], a[minindex]) < 0 { // Use the comparison function to decide if we need to swap
				minindex = j
			}
		}
		// Swap the found minimum element with the element at index i
		a[i], a[minindex] = a[minindex], a[i]
	}
}

func main() {

	result := []string{"a", "A", "1", "b", "B", "2", "c", "C", "3"}
	AdvancedSortWordArr(result, Compare)

	fmt.Println(result)
}

//[1 2 3 A B C a b c]
//seletion sort
