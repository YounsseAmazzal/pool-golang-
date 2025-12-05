package main

import (
	"fmt"
)

func ActiveBits(n int) int {
	count := 0
	for n > 0 {
		count += n % 2
		n = n / 2
	}
	return count
}
func main() {
	fmt.Println(ActiveBits(7))
}
