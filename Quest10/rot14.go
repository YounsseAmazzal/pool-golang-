package main

import (
	"github.com/01-edu/z01"
)

func Rot14(s string) string {
	result := ""
	for _, char := range s {
		if char >= 'a' && char <= 'z' {
			// For lowercase letters
			result += string(rune('a' + (char-'a'+14)%26)) //Ensures that any value beyond 'z' returns to the beginning of the alphabet ('a').
		} else if char >= 'A' && char <= 'Z' {
			// For uppercase letters
			result += string(rune('A' + (char-'A'+14)%26))
		} else {
			// For non-alphabetic characters
			result += string(char)
		}
	}
	return result
}

func main() {
	result := Rot14("Hello! How are You?")

	for _, r := range result {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

//Vszzc! Vck ofs Mci?
