package main

import (
	"fmt"
)

func BasicAtoi(s string) int {
	v := 0
	for _, a := range s {
		if !(a>= '0' && a <='9') {	// Check if the character is a digit
			return 0
		}
		v = v*10 + int(a-'0')
		
	}
	return v
}

func main() {
	fmt.Println(BasicAtoi("12345"))
	fmt.Println(BasicAtoi("0000000012345"))
	fmt.Println(BasicAtoi("000000"))
}
