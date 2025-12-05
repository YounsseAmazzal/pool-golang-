package main

import (
	"fmt"
)

func Unmatch(a []int) int {
	Unmatch := 0
	for _, char := range a {
		Unmatch ^= char
	}
	if Unmatch == 0 {
		return -1
	}
	return Unmatch
}
func main() {
	a := []int{1, 2, 3, 1, 2, 3, 4}
	unmatch := Unmatch(a)
	fmt.Println(unmatch)
}

//a ^ a = 0 (أي رقم عند عمل XOR مع نفسه ينتج 0)
//  (أي رقم عند عمل XOR مع 0 يبقى كما هو)
//num  unmatchbeforXOR (XOR)  unmachafter
//1     ||    0   ||    1^0  ||  1
//2     ||    1   ||    1^2	  ||  3
//3  ||    3 ||    3^3	  ||  0
//4     ||    0  ||    4^0	  ||  4
