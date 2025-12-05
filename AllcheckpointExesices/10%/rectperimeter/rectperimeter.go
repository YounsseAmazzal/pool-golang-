package main

import (
	"fmt"
)

func RectPerimeter(w, h int) int {
	Perimeter := 2 * (w + h)
	if w < 0 || h < 0 {
		return -1
	}
	return Perimeter
}
func main() {
	fmt.Println(RectPerimeter(10, 2))
	fmt.Println(RectPerimeter(434343, 898989))
	fmt.Println(RectPerimeter(10, -2))
}
