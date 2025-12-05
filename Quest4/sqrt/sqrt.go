package main

import (
	"fmt"
)
func Sqrt(nb int) int {
	if nb==0{
		return 0
	}
	Sqrt:=0
	for i:=0;i<=nb;i++{
		if i*i==nb{
			Sqrt=i
			break
		}
	}
	return Sqrt
}
func main() {
	fmt.Println(Sqrt(4))
	fmt.Println(Sqrt(3))
}