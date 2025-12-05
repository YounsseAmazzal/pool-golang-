package main

import (
	"github.com/01-edu/z01"
)

func DescendComb() {

	for i := 99; i >= 01; i-- {
		for j := 98; j >= 0; j-- {
			z01.PrintRune(rune(i/10 + '0'))
			z01.PrintRune(rune(i%10 + '0'))
			z01.PrintRune(' ')
			z01.PrintRune(rune(j/10 + '0'))
			z01.PrintRune(rune(j%10 + '0'))
			if !(i == 01 && j == 00) {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}

		}
	}
}
func main() {
	DescendComb()
}

//98/10 +48 =57/rune(57)=9
//98%10 +48=56/rune(56)=8
//result=98

//output 99 98, 99 97, 99 96, 99 95, 99 94, ..., 03 01, 03 00, 02 01, 02 00, 01 00$
