package main

import (
	"fmt"
)

func Join(strs []string, sep string) string {
	newstring := ""
	for _, str := range strs {
		newstring += str
		if str != strs[len(strs)-1] {
			newstring += ":"
		}
	}
	return newstring
}
func main() {
	toConcat := []string{"Hello!", " How", " are", " you?"}
	fmt.Println(Join(toConcat, ":"))
}
// // $ go run .
// Hello!: How: are: you?
// $