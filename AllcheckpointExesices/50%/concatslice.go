package main

import (
	"fmt"
)

// func count(a,b []int)[]int{
// 	newslice:=make([]int,0)
// 	for i:=0 ;i<len(a);i++{
// 		newslice = append(newslice, []int{a[i]}...)
// 	}
// 	newslice = append(newslice, )
// 	return newslice
// }
func ConcatSlice(slice1, slice2 []int) []int {
	newslice := make([]int, 0)

	// if len(slice1)==len(slice2){
		for i:=0;i < len(slice1);i++ {
			newslice = append(newslice, slice1[i])
		}
	// 	for j:=0;j < len(slice2);j++{
	// 		newslice = append(newslice, slice2[j])
	// 	}
	// }
	// if len(slice1)==0{
		// for i:=0;i < len(slice1);i++ {
		// 	newslice = append(newslice, slice1[i])
		// }
		for j:=0;j < len(slice2);j++{
			newslice = append(newslice, slice2[j])
		// }
	}
	// if len(slice2)==0{
	// 	for i:=0;i < len(slice1);i++ {
	// 		newslice = append(newslice, slice1[i])
	// 	// }
	// 	// for j:=0;j < len(slice2);j++{
	// 	// 	newslice = append(newslice, slice2[j])
	// 	}
	// }
	// for i < len(slice1) {
	// 	i++
	// }
	// for j < len(slice2) {
	// }
	return newslice
}
func main() {
	fmt.Println(ConcatSlice([]int{1, 2, 3}, []int{4, 5, 6}))
	fmt.Println(ConcatSlice([]int{}, []int{4, 5, 6, 7, 8, 9}))
	fmt.Println(ConcatSlice([]int{1, 2, 3}, []int{}))
}
// $ go run .
// [1 2 3 4 5 6]
// [4 5 6 7 8 9]
// [1 2 3]
