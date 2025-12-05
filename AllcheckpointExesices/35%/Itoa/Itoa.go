package main

import (
	"fmt"
)
func Itoa(n int) string {
	if n==0{
		return "0"
	}
	negative:=false
	if n<0{
		negative=true
		n=-n
	}
	var runes[]rune
	for n>0{
		digets:=n%10
		runes=append([]rune{rune(digets)+'0'},runes...)
		n/=10
	}
	if negative {
		runes = append([]rune{'-'}, runes...)
	}
	return string(runes)
}
func main() {
    fmt.Println(Itoa(12345))
    fmt.Println(Itoa(0))
    fmt.Println(Itoa(-1234))
    fmt.Println(Itoa(987654321))
}