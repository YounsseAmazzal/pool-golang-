package main

import (
	"fmt"
)

func PrintNbr(slice []int) {
	for _, num := range slice {
		fmt.Print(num)
	}
	fmt.Println()

}
func ForEach(f func([]int), a []int) {
	f(a)
}
func main() {
	a := []int{1, 2, 3, 4, 5, 6}
	ForEach(PrintNbr, a)
}

//123456
