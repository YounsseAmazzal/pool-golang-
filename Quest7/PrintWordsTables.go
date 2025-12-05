package main

import (
	"github.com/01-edu/z01"
)

func SplitWhiteSpaces(s string) []string {
	word := ""
	resultstring := make([]string, 0)
	for _, char := range s {
		if char == ' ' {
			resultstring = append(resultstring, word)
			word = ""
		} else {
			word += string(char) //that put every char in our string
		}
	}
	if word != "" {
		resultstring = append(resultstring, word)
	}
	return resultstring
}
func PrintWordsTables(a []string) {

	for _, str := range a {
		for _, char := range str {
			z01.PrintRune(rune(char))
		}
		z01.PrintRune('\n')
	}
}

func main() {
	a := SplitWhiteSpaces("Hello how are you?")
	PrintWordsTables(a)
}

//outpot
// Hello
// how
// are
// you?
// $
