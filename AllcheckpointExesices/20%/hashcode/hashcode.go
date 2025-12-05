package main

import (
	"fmt"
)

func HashCode(dec string) string {

	runes := ""
	for _, val := range dec {
		if (val <= 32 && val <= 126) {
			val = val + rune(33)
		}
		u := val + rune(len(dec))%127
		runes += string(u)
	}
	return runes
}
func main() {
	fmt.Println(HashCode("A"))
	fmt.Println(HashCode("A!B"))
	fmt.Println(HashCode("BAC"))
	fmt.Println(HashCode("Hello World"))
}

// B
// CD
// EDF
// Spwwz+bz}wo
