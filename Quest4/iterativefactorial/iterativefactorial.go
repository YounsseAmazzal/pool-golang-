package main

import (
	"fmt"
)

func IterativeFactorial(nb int) int {
	if nb<0||nb>12{  	// 13! = 6227020800 which overflows int (max int32 is 2147483647)
		return 0
	}
	result := 1
	for a := 1; a <= nb; a++ {
		result *= a
	}
	return result
}
func main() {
	arg := 4
	fmt.Println(IterativeFactorial(arg))
}
