package main

import (
	"fmt"
	"os"
)

func FirstWord(s string) string {
	if s == "" {
		return ""
	}
	newstring := ""
	start := false
	for _, char := range s {
		if start && char == ' ' {
			return newstring
		} else if char != ' ' {
			newstring += string(char)
			start = true
		}
	}
	return newstring

}

func lastword(s string) string {
	newstring := ""
	for i := len(s) - 1; i >= 0; i-- {
		newstring += string(s[i])
	}
	n := FirstWord(newstring)
	d := ""
	for i := len(n) - 1; i >= 0; i-- {
		d += string(n[i])
	}
	return d + "\n"

}
func main() {
	argements := os.Args[1:]
	if len(argements) > 0 {
		for i := 0; i < len(argements); i++ {
			fmt.Print(lastword(argements[i]))
		}
	}

}
