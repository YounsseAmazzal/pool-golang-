package main

import (
	"fmt"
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
		} else {
			newstring += string(char)
			start = true
		}

	}
	return newstring

}
func LastWord(s string) string {
	if len(s) == 0 {
		return ""
	}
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
	fmt.Print(LastWord("this        ...       is sparta, then again, maybe    not"))
	fmt.Print(LastWord(" lorem,ipsum "))
	fmt.Print(LastWord(" "))
}

// $ go run . | cat -e
// not$
// lorem,ipsum$
// $
// $
