package main

import (
	"fmt"
)

func FirstWord(s string) string {
	if len(s) == 0 {
		return "\n"
	}
	res:=""
	for a := 0; a < len(s); a++ {
		if s[a]==' '{
			break
		}
		res+=string(s[a])
	}

	return res+"\n"

}
func main() {
	fmt.Print(FirstWord("hello there"))
	fmt.Print(len(FirstWord("hello there")))
	fmt.Print(FirstWord(""))
	fmt.Print(FirstWord("hello   .........  bye"))
}
