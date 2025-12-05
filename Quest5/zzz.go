package main

import (
	// "fmt"
	"github.com/01-edu/z01"
)
func NRune(s string, n int) rune {
	for i:=0;i<len(s);i++{
		if i==n{
			return rune(s[i-n])
		}
	}
	return 0
}
func main() {
	z01.PrintRune(NRune("Hello!", 3))
	z01.PrintRune(NRune("Salut!", 2))
	z01.PrintRune(NRune("Bye!", -1))
	z01.PrintRune(NRune("Bye!", 5))
	z01.PrintRune(NRune("Ola!", 4))
	z01.PrintRune('\n')
}