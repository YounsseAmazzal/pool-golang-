package main

import (
	"fmt"
)

func Canjump(input []uint) bool {
	if len(input) == 0 {
		return false
	}
	if len(input) == 1 {
		return true
	}

	pos := 0
	for pos < len(input) {
		steps := int(input[pos])
		pos += steps
		if steps==0{
			return false
		}
		if pos == len(input)-1 {
			return true
		}
		if pos>len(input)-1{
			return false
		}
	}
	return false
}

func main() {
	input1 := []uint{2, 3, 1, 1, 4}
	fmt.Println(Canjump(input1)) // true

	input2 := []uint{3, 2, 1, 0, 4}
	fmt.Println(Canjump(input2)) // false

	input3 := []uint{0}
	fmt.Println(Canjump(input3)) // true
}


// Position: 0  1  2  3  4
// Steps:    2  3  1  1  4
//           ^

// // Starting from position 0, you have 2 steps to move forward. This means you will move to positions 2.

// Position: 0  1  2  3  4
// Steps:    2  3  1  1  4
//                 ^

// // From position 2, you have 1 step, so you will move to position 3.

// Position: 0  1  2  3  4
// Steps:    2  3  1  1  4
//                    ^

// // Finally, from position 3, you have 1 step to reach the last index at position 4 confirming that it's possible so the output will be "True".

// Position: 0  1  2  3  4
// Steps:    2  3  1  1  4
