package main

import "fmt"

func Quecksort(arr []int) []int {
	if len(arr) < 2 {
		return arr
	}
	pivot := arr[len(arr)-1]
	right := []int{}
	left1 := []int{}
	for i := 0; i < len(arr); i++ {
		if arr[i] > pivot {
			left1 = append(left1, arr[i])
		} else if arr[i] < pivot {
			right = append(right, arr[i])

		}
	}
	return append(append(Quecksort(right), pivot), Quecksort(left1)...)
}
func Abort(a, b, c, d, e int) int {
	arr := []int{a, b, c, d, e}
	arr2 := Quecksort(arr)
	return arr2[2]
}
func main() {
	// arr := []int{12, 32, 4, 5, 67, 21, 34}
	// Quecksort(arr)
	// sortQuest := Quecksort(arr)
	// fmt.Println(sortQuest)
	middle := Abort(2, 3, 8, 5, 7)
	fmt.Println(middle)
}

//5
