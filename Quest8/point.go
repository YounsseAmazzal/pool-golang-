package main

import (
	"fmt"
)

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 4
	ptr.y = 21
}

func main() {
	points := &point{}
	fmt.Printf("x = %d, y = %d\n", points.x, points.y)
	setPoint(points)

	fmt.Printf("x = %d, y = %d\n", points.x, points.y)
}
