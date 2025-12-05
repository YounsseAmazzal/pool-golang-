package main

import (
	"fmt"
)

func LoafOfBread(str string) string {
	if len(str) <= 5 {
		return "Invalid input\n"
	}
	newords := ""

	for i := 0; i < len(str); i++ {
		newords += string(str[i])

		if (i+1)%5 == 0 && i+1 < len(str) {
			newords += " "
		}

	}
	return  newords
}
func main() {
	fmt.Println(LoafOfBread("deliciousbread"))
	fmt.Println(LoafOfBread("This is a loaf of bread"))
	fmt.Println(LoafOfBread("loaf"))
}

// $ go run . | cat -e
// delic ousbr ad$
// Thisi aloaf ofbre d$
// Invalid Output$
