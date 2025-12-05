package main

import (
	"fmt"
)

func Split(s, sep string) []string {
	resultstring := make([]string, 0, len(s))
	current := 0
	for a := 0; a <= len(s)-len(sep); a++ {
		if (s[a : a+len(sep)]) == sep {
			resultstring = append(resultstring, s[current:a])
			current = a + len(sep)
			a += len(sep) - 1

		}

	}
	resultstring = append(resultstring, s[current:])
	return resultstring
}

func main() {
	s := "HelloHAhowHAareHAyou?"
	fmt.Printf("%#v\n", Split(s, "HA"))
}

// []string{"Hello", "how", "are", "you?"}
