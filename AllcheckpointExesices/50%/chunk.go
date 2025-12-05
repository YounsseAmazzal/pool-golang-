package main

import (
	"fmt"
	
)

// func split(slice []int,i int,size int)[]int{
// 	if len(slice)==0{
// 		return []int{}
// 	}

// }
func Chunk(slice []int, size int) {
	if size <= 0 {
		fmt.Println()
		return//import thing
	}
	newslice:=make([][]int,0)
	for i:=0;i<len(slice);i+=size{
		end:=i+size
		if end>len(slice){
			end=len(slice)
		}

		// newslice1:=slice[i:size]
		// if len(slice)%size==0{
		// split(slice,size)
		newslice=append(newslice,slice[i:end])
		
	}
	fmt.Println(newslice)
	// newslice1=slice[slice[i]:len(slice)]
		// if i>size{
		// newslice1:=slice[slice[i]:slice[i+size]]
		// newslice=append(newslice,newslice1)

		// }
	
}

func main() {
	// Chunk([]int{}, 10)
	Chunk([]int{0, 1, 2, 3, 4, 5, 6, 7}, 0)
	Chunk([]int{0, 1, 2, 3, 4, 5, 6, 7}, 3)
	Chunk([]int{0, 1, 2, 3, 4, 5, 6, 7}, 5)
	Chunk([]int{0, 1, 2, 3, 4, 5, 6, 7}, 4)
}
// []

// [[0 1 2] [3 4 5] [6 7]]
// [[0 1 2 3 4] [5 6 7]]
// [[0 1 2 3] [4 5 6 7]]