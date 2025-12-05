package main

import (
	"fmt"
)
func SaveAndMiss(arg string, num int) string {
	if num<=0{
		return arg
	}
	res:=""
	saveMode := true
	for i:=0;i<len(arg);i+=num{
		end:=i+num
	if end>len(arg){
		end=len(arg)
	}
	chunk:=arg[i:end]
	if saveMode{
	res+=string(chunk)
	}
	saveMode=!saveMode
}
	return res
}
func main() {
	fmt.Println(SaveAndMiss("123456789", 3))
	fmt.Println(SaveAndMiss("abcdefghijklmnopqrstuvwyz", 3))
	fmt.Println(SaveAndMiss("", 3))
	fmt.Println(SaveAndMiss("hello you all ! ", 0))
	fmt.Println(SaveAndMiss("what is your name?", 0))
	fmt.Println(SaveAndMiss("go Exercise Save and Miss", -5))
}

// 123789$
// abcghimnostuz$
// $
// hello you all ! $
// what is your name?$
// go Exercise Save and Miss$
