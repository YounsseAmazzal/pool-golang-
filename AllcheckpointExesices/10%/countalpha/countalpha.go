package main

import (
	"fmt"
)

func CountAlpha(s string) int {
	v := 0
	n := len(s) - 1
	for a := 0; a <= n; a++ {
		if (s[a] >= 'a' && s[a] <= 'z') || (s[a] >= 'A' && s[a] <= 'Z') {
			v++
		}
	}
	return v
}
func main() {
	fmt.Println(CountAlpha("Hello world"))
	fmt.Println(CountAlpha("H e l l o"))
	fmt.Println(CountAlpha("H1e2l3l4o"))
}
