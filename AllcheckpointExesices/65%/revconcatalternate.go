package main

import (
	"fmt"
)

func RevConcatAlternate(slice1, slice2 []int) []int {
	result:=make([]int,0)
	if len(slice1)==len(slice2){
		for i, j := len(slice1)-1, len(slice2)-1; i >=0 && j >= 0;i--{
		result = append(result, slice1[i],slice2[j])
		
			
			j--
		}
		
	}
	if len(slice2)>len(slice1){
		for j:=len(slice2)-1;j>=0;j--{
			result=append(result,slice2[j])
			if len(slice2[j:])==len(slice1){
			for i,j:=len(slice1)-1,len(slice2[:j])-1;i>=0;{
				result=append(result,slice1[i],slice2[j])
				i--
				j--
				}
				break
			}
		}

	}
	if len(slice1)>len(slice2)&&len(slice2)!=0{
		for i:=len(slice1)-1;i>=0;i--{
			result = append(result, slice1[i])
			if len(slice1[:i])==len(slice2){
				for i,j:=len(slice1[:i])-1,len(slice2)-1;j>=0;{
					result=append(result, slice1[i],slice2[j])
					j--
					i--
				}
				break
			}
		}
	}else if len(slice1)>len(slice2)&&len(slice2)==0{
		for i:=len(slice1)-1;i>=0;i--{
			result = append(result, slice1[i])
		}

	}
	return result
}
func main() {
	fmt.Println(RevConcatAlternate([]int{1, 2, 3}, []int{4, 5, 6}))
	fmt.Println(RevConcatAlternate([]int{1, 2, 3}, []int{4, 5, 6, 7, 8, 9}))
	fmt.Println(RevConcatAlternate([]int{1, 2, 3, 9, 8}, []int{4, 5}))
	fmt.Println(RevConcatAlternate([]int{1, 2, 3}, []int{}))
}
// [3 6 2 5 1 4]
// [9 8 7 3 6 2 5 1 4]
// [8 9 3 2 5 1 4]
// [3 2 1]
