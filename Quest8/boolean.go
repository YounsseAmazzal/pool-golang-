package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, a := range s {
		z01.PrintRune(rune(a))
	}
	z01.PrintRune('\n')
}

func isEven(nbr int) bool {
	return nbr%2 == 0
}

func main() {
	lenghArgs := len(os.Args[1:])
	Evenmsg := "I have an even number in Arguments"
	Oddmsg := "I have an odd number in Arguments"
	if isEven(lenghArgs) {
		printStr(Evenmsg)
	} else {
		printStr(Oddmsg)
	}
}

//$ go run . "not" "odd"
// I have an even number of arguments
// $ go run . "not even"
// I have an odd number of arguments
