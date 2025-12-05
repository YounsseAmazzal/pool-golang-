package main

import (
	"fmt"
	"os"
)

func gcd(a, b int) int {
	if b == 0 {
		return a
	}
	return gcd(b, a%b)
}
func args(s string) int {
	v := 0
	for _, char := range s {
		v = v*10 + int(char-'0')
	}
	return v
}
func main() {
	argements := os.Args[1:]
	if len(argements) >2 || len(argements) < 1 {
		fmt.Println(" ")
		return
	}
	n1 := args(argements[0])
	n2 := args(argements[1])
	younsse := gcd(n1, n2)
	// n2:=args(char)
	fmt.Println(younsse)
}
