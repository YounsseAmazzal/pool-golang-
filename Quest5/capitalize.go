package main

import (
	"fmt"
)

func isletter(char rune) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
}

func Capitalize(s string) string {
	runes := []rune(s)
	for c := 0; c < len(runes); c++ {
		if c == 0 || !isletter(runes[c-1]) { ////al condition 2 hiya chek dyal ay 7arf akhor 9bil bdayat el kalima
			// Capitalize the first letter of the word
			if runes[c] >= 'a' && runes[c] <= 'z' {
				runes[c] = runes[c] - 32
			}
		} else {
			// Lowercase the rest of the letters
			if runes[c] >= 'A' && runes[c] <= 'Z' {
				runes[c] = runes[c] + 32
			}
		}
	}
	return string(runes)
}

func main() {
	fmt.Println(Capitalize("Hello! How are you? How+are+things+4you?"))
}
