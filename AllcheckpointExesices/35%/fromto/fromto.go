package main

import (
	"fmt"
)

func atoa(a int) string {
if a==0{
return "0"
}
var runes[]rune
for a>0{
	digit:=a%10
	runes=append([]rune{rune(digit)+'0'},runes...)
	a/=10 
}
return string(runes)
}
func FromTo(from int, to int) string {
	if from > 99 || to > 99 || from < 0 || to < 0 {
		return "Invalid"
	}
	newstring:=""
	if from<to {
		for i:=from ;i<=to ;i++{
			if i<10{
				newstring+="0"+atoa(i)
			}else{
				newstring+=atoa(i)
			}
			if i<to {
				newstring+=", "
			}
		}
	}
	if from>to {
		for i:=from ;i>=to;i--{
			if i<10{
				newstring+="0"+atoa(i)
			}else{
				newstring+=atoa(i)
			}
			if i>to{
				newstring+=", "
			}
		} 
	}
	if from == to {
		newstring +=atoa(from)
	}
	// fmt.Println(newstring)
	return newstring + "\n"

}
func main() {
		// fmt.Println(atoa(12))
	fmt.Print(FromTo(1, 11))
	fmt.Print(FromTo(10, 1))
	fmt.Print(FromTo(10, 10))
	fmt.Print(FromTo(100, 10))
}

// $ go run . | cat -e
// 01, 02, 03, 04, 05, 06, 07, 08, 09, 10$
// 10, 09, 08, 07, 06, 05, 04, 03, 02, 01$
// 10$
// Invalid$
