package main

import (
	"fmt"
)

func ConcatParams(args []string) string {
	size := 0
	for _, arg := range args {
		size += len(arg) + 1
	}
	youn := make([]byte, size)
	for _, arg := range args {
		youn = append(youn, arg...)
		youn = append(youn, '\n')
	}
	return string(youn)
}
func main() {
	test := []string{"Hello", "how", "are", "you?"}
	fmt.Println(ConcatParams(test))
}
