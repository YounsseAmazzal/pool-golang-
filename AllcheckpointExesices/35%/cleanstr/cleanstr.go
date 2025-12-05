package main

import (
	"fmt"
	"os"
)

func split(s string) []string {
	resultword := make([]string, 0, len(s))
	word := ""
	isword:= false
	for _, char := range s {
		if char == ' ' {     
			if isword {
				resultword = append(resultword, word)
				isword=false
				word=""
			}
		} else {
			word += string(char)
			isword = true
		}
	}
	if isword {
		resultword = append(resultword, word)
	}
	return resultword
}
func main() {
	argements := os.Args[1:]
	if len(argements) != 1 {
		fmt.Print("\n")
		return
	}
	newstring := split(argements[0])
	newstring2:=""
	for i, char := range newstring {
		newstring2+=char
		if i!=len(newstring)-1{
			 newstring2+=" "
		}
	}
	fmt.Println(newstring2)

}

// $ go run . "you see it's easy to display the same thing" | cat -e
// you see it's easy to display the same thing$
// $ go run . " only    it's  harder   "
// only it's harder$
// $ go run . " how funny" "Did you   hear Mathilde ?"

// $ go run . ""

// $
