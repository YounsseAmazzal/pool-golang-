package main

import (
	"fmt"
)

func merge(left, right []string) []string {
	result := make([]string, 0, len(left)+len(right))
	leftIndex, rightIndex := 0, 0

	for leftIndex < len(left) && rightIndex < len(right) {
		if len(left[leftIndex]) < len(right[rightIndex]) {
			result = append(result, left[leftIndex])
			leftIndex++
		} else {
			result = append(result, right[rightIndex])
			rightIndex++
		}
	}

	// Append remaining elements
	result = append(result, left[leftIndex:]...)
	result = append(result, right[rightIndex:]...)

	return result
}
func MergeSort(slice []string) []string {
	if len(slice) <= 1 {
		return slice
	}

	mid := len(slice) / 2
	right := MergeSort((slice[:mid]))
	left := MergeSort(slice[mid:])

	return merge(left, right)
}

func main() {
	slice := []string{"Pineapple", "Honey", "Mushroom", "Tea", "Pepper", "Milk"}
	// fmt.Println(lenthstringslice(slice))
	// arr := []int{38, 27, 43, 3, 9, 82, 10}
	// fmt.Println("Unsorted:", arr)
	sortarr := MergeSort(slice)
	fmt.Println("Unsorted:", sortarr)

}

// [Tea Milk Honey Pepper Mushroom Pineapple]$
