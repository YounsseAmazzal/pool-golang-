package main

import (
	"fmt"
)

func removeemtyslice(ptr *[]string) {
	if ptr == nil || *ptr == nil {
		return
	}
	j := 0
	for i := 0; i < len(*ptr); i++ {
		if (*ptr)[i] != "" {
			(*ptr)[j] = (*ptr)[i]
			j++
		}
	}
	(*ptr) = (*ptr)[:j]
}
func Compact(ptr *[]string) int {
	count := 0
	for _, char := range *ptr { // Dereferencing ptr
		if char != "" {
			count++
		}
	}
	return count
}
func main() {
	a := make([]string, 5)
	a[0] = "a"
	a[2] = "b"
	a[4] = "c"
	for _, v := range a {
		fmt.Println(v)
	}
	fmt.Println("Size after compacting:", Compact(&a))
	removeemtyslice(&a)
	for _, v := range a {
		fmt.Println(v)
	}
	fmt.Println(a)

}

// $ go run .
// a

// b

// c

// Size after compacting: 3
// a
// b
// c
// $
