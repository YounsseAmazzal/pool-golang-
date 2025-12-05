package main

import (
	"fmt"
)

func ThirdTimeIsACharm(str string) string {
	if len(str)<3{
		return "\n"
	}
	newString := ""
	for i := 0; i < len(str); i++ {
		if (i+1)%3 == 0 {
			newString += string(str[i])
		}
	}
	return newString+"\n"

}
func main() {
	fmt.Print(ThirdTimeIsACharm("123456789"))
	fmt.Print(ThirdTimeIsACharm(""))
	fmt.Print(ThirdTimeIsACharm("a b c d e f"))
	fmt.Print(ThirdTimeIsACharm("12"))
}

// $ go run . | cat -e
// 369$
// $
// b e$
// $
