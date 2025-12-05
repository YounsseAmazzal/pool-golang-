// package main

// import (
// 	"fmt"
// )

// func BasicAtoi2(s string) int {
// 	ar := []rune(s)           //covert the string to the rune slice
// 	n := len(s) - 1           //Stores the length of the string for use in the loop.
// 	b := 0                    //This variable stores the final converted integer.
// 	for a := 0; a <= n; a++ { //Iterates through each character of the string.
// 		if ar[a] < '0' || ar[a] > '9' { //Check if the Character is a Digit.
// 			return 0
// 		} else {
// 			b = b*10 + int(ar[a]) - '0' //Convert Character to Integer
// 		}

// 	}
// 	return b //Return the Final Integer
// }

// func main() {
// 	fmt.Println(BasicAtoi2("123495"))
// 	fmt.Println(BasicAtoi2("0000000012345"))
// 	fmt.Println(BasicAtoi2("012 345"))
// 	fmt.Println(BasicAtoi2("Hello World!"))
// }
package main
import "fmt"
func checkhchar(s rune)bool{
	if s>='a'&&s<='z'||s==' '{
		return false
	}
	return true
}
func BasicAtoi2(s string) int {
	if len(s)==0{
		return 0
	}
	v:=0
	for a:=0;a<=len(s)-1;a++{
		if !checkhchar(rune(s[a])){
			return 0 
		}
		v=v*10+int(s[a]-'0')
	}
	return v
}

func main() {
	fmt.Println(BasicAtoi2("12345"))
	fmt.Println(BasicAtoi2("0000000012345"))
	fmt.Println(BasicAtoi2("012 345"))
	fmt.Println(BasicAtoi2("Hello World!"))
}