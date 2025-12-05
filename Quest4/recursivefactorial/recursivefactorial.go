package main

import (
	"fmt"
)

func RecursiveFactorial(nb int) int {
	if nb<0||nb>12{
		return 0
	}
	if nb == 0 || nb == 1 { //its very important condition due to in factorial 1!=1 and 1!-1
		return 1
	}
	return nb * RecursiveFactorial(nb-1)

}
func main() {
	arg := 4
	fmt.Println(RecursiveFactorial(arg))
}
