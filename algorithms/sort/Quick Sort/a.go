package main

import "fmt"

func Queck(arr []int)[]int {
	if len(arr)<2{
		return arr
	}
	pivot:=arr[len(arr)-1]
	right:=[]int{}
	left:=[]int{}
	for i:=0;i<len(arr);i++{
		if arr[i]<pivot{
			left = append(left, arr[i])
		}else if arr[i]>pivot{
			right = append(right, arr[i])
		}
	}
	fmt.Println(pivot)
	return append(append(Queck(left),pivot),Queck(right)...)
}
func main() {
	arr := []int{23, 32, 15, 25, 7, 8, 21}
	fmt.Print(Queck(arr))
}
