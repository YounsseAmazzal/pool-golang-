package main

import (
	"fmt"
)

//	func isinique(str)bool{
//		return str>='a'&&str<='z'||str<='A'&&str>='Z'||str>='0'&&str=<'9'
//	}

func isfindrune(a rune,str string)bool{
	for _,char:=range str {
		if char==a{
			return true
		}
	}
	return false
}
func WeAreUnique(str1 , str2 string) int {
if len(str1)==0 &&len(str2)==0{
	return -1
}
count:=0
//chi
for _,char1:=range str1{
	if !isfindrune(char1 ,str2){
		count++
	}
}
for _,char2:=range str2{
	if !isfindrune(char2,str1){
		count++
	}
}
return count
}
func main() {
	fmt.Println(WeAreUnique("foo", "boo"))
	fmt.Println(WeAreUnique("", ""))
	fmt.Println(WeAreUnique("abc", "def"))
}

// 2
// -1
// 6
