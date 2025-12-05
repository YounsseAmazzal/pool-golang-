package main

import (
	"fmt"
)

func Enigma(a ***int, b *int, c *******int, d ****int) {
	another1 := ***a
	another2 := *******c
	***a = *b
	*b = ****d
	*******c = another1
	****d = another2
	// *******c, *b, ****d, ***a = ***a, ****d, *******c, *b

}
func main() {
	x := 5
	y := &x
	z := &y
	a := &z

	w := 2
	b := &w

	u := 7
	e := &u
	f := &e
	g := &f
	h := &g
	i := &h
	j := &i
	c := &j

	k := 6
	l := &k
	m := &l
	n := &m
	d := &n

	fmt.Println(***a)
	fmt.Println(*b)
	fmt.Println(*******c)
	fmt.Println(****d)

	Enigma(a, b, c, d)

	fmt.Println("After using Enigma")
	fmt.Println(***a)
	fmt.Println(*b)
	fmt.Println(*******c)
	fmt.Println(****d)

}

// // $ go run .
// 5
// 2
// 7
// 6
// After using Enigma
// 2
// 6
// 5
// 7
// $
