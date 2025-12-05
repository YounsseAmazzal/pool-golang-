package main

import (
	"fmt"
)

func combrev() {
	first:=true
	for i := 9; i >= 2; i-- {
		for j := 8; j >= 1; j-- {
			for k := 7; k >= 0; k-- {
				if i>j&&j>k{
					if !first {
						fmt.Print(", ")
					}
					fmt.Print(i)
					fmt.Print(j)
					fmt.Print(k)
					first=false
				}
			}
		}
	}
	fmt.Println()
}
func main() {
	combrev()
}
