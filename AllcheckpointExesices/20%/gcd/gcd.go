package main

import (
	"fmt"
)

func Gcd(a, b uint) uint {
	if a==0||b==0{
		return 0
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func main() {
	fmt.Println(Gcd(42, 10))
	fmt.Println(Gcd(42, 12))
	fmt.Println(Gcd(14, 77))
	fmt.Println(Gcd(17, 3))
}

// GCD(a, b) = GCD(b, a % b)
// وكنكرر العملية حتى واحد العدد يصير 0.

// مثال:

// GCD(48, 18)

// 	48 % 18 = 12

// 	18 % 12 = 6

// 	12 % 6 = 0

// 	👉 GCD=6
