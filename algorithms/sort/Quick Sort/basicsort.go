package main

import "fmt"

func Quicksort(arr []int) []int {
	if len(arr) < 2 {
		return arr
	}
	pivot := arr[len(arr)-1]
	left := []int{}
	right := []int{}
	for i := 0; i < len(arr); i++ {
		if arr[i] > pivot {
			right = append(right, arr[i])
		} else if arr[i] < pivot {
			left = append(left, arr[i])

		}
	}
	return append(append(Quicksort(left), pivot), Quicksort(right)...)
}
func main() {
	arr := []int{42, 7, 23, 19, 5}
	 
	fmt.Println(Quicksort(arr))
}
