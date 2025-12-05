package main

import (
	"fmt"
)

func SplitWhiteSpaces(s string) []string {
	resultword := make([]string, 0, len(s)+1)
	word := ""
	inword := false
	for _, char := range s {
		if char == ' ' {
			if inword {
				resultword = append(resultword, word)
				word = ""
				inword = false
			}
		} else {
			word += string(char)
			inword = true
		}
	}
	// Append last word if exists
	if inword {
		resultword = append(resultword, word)
	}
	return resultword
}

func main() {
	fmt.Printf("%#v\n", SplitWhiteSpaces("Hello how are you? "))
}

//outpot []string{"Hello", "how", "are", "you?"}
