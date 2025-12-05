package main

import "fmt"

func QuadA(x, y int) {
	for j := 0; j <= y; j++ {
		for i := 0; i <= x; i++ {
			if i == 0 && j == 0 {
				fmt.Print("O")
			} else if i > 0 && i < x && j == 0 {
				fmt.Print("-")
			} else if i == x && j == 0 {
				fmt.Print("O")
			} else if i == 0 && j > 0 && j < y {
				fmt.Print("|")
			} else if i == 0 && j == y {
				fmt.Print("O")
			} else if i > 0 && i < x && j == y {
				fmt.Print("-")
			} else if i == x && j > 0 && j < y {
				fmt.Print("|")
			} else if i == x && j == y {
				fmt.Print("O")
			} else {
				fmt.Print(" ")
			}

		}
		fmt.Println()
	}
}
func main() {
	QuadA(5, 3)
}
