package main

import (
	"fmt"
)

func checkValid(base string) bool {
	// A base must contain at least 2 characters
	if len(base) < 2 {
		return false
	}

	// Each character of the base must be unique
	charMap := make(map[rune]bool)
	for _, char := range base {
		if charMap[char] || char == '+' || char == '-' {
			return false
		}
		charMap[char] = true
	}

	return true
}
func getIndex(char rune, base string) int {
	for i, c := range base {
		if c == char {
			return i
		}
	}
	return -1
}
func AtoiBase(s string, base string) int {
	// Check if the base is valid
	if !checkValid(base) {
		return 0
	}

	// Convert the string to the integer value
	result := 0
	baseLength := len(base)
	for _, char := range s {
		// Find the index of the character in the base
		index := getIndex(char, base)
		if index == -1 {
			// If the character is not in the base, return 0 (invalid input)
			return 0
		}
		// Update the result
		result = result*baseLength + index
	}

	return result
}

func main() {
	fmt.Println(AtoiBase("125", "0123456789"))
	fmt.Println(AtoiBase("1111101", "01"))
	fmt.Println(AtoiBase("7D", "0123456789ABCDEF"))
	fmt.Println(AtoiBase("uoi", "choumi"))
	fmt.Println(AtoiBase("bbbbbab", "-ab"))
}
