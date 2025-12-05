package main

import (
	"fmt"
	
)
func putthem(a,b []int)[]int{
	newslice:=make([]int,0)
	i,j:=0,0
	for i<len(a)&&j<len(b){
		newslice = append(newslice, a[i],b[i])
		i++
		j++
	}
	for i<len(a){
		newslice = append(newslice, a[i])
		i++
	}
	for j<len(b){
		newslice = append(newslice, b[j])
		j++
	}
 	return newslice
}
func ConcatAlternate(slice1, slice2 []int) []int {
	// newslice:=make([]int,0)
	if len(slice1)<len(slice2){
		return putthem(slice2,slice1)
	}
	return putthem(slice1,slice2)
}
func main() {
	fmt.Println(ConcatAlternate([]int{1, 2, 3}, []int{4, 5, 6}))
	fmt.Println(ConcatAlternate([]int{2, 4, 6, 8, 10}, []int{1, 3, 5, 7, 9, 11}))
	fmt.Println(ConcatAlternate([]int{1, 2, 3}, []int{4, 5, 6, 7, 8, 9}))
	fmt.Println(ConcatAlternate([]int{1, 2, 3}, []int{}))
}
// $ go run .
// [1 4 2 5 3 6]
// [1 2 3 4 5 6 7 8 9 10 11]
// [4 1 5 2 6 3 7 8 9]
// [1 2 3]