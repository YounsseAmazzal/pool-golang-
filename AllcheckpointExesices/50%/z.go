package main

import (
	"fmt"
)
func SaveAndMiss(arg string, num int) string {
	if num==0||num<0{
		return arg
	}
	if arg==""{
		return ""
	}
	result:=make([]string,0)
	res:=""
	for i:=0;i<len(arg);i++{
		if (i+1)%num==0&&i!=len(arg){
			i==num
			result = append(result, res)
		}
		res+=string(rune(arg[i]))
	}
	add:=""
	for _,char:=range result {
		add+=char
	}
	return add
}
func main() {
	fmt.Println(SaveAndMiss("123456789", 3))
	fmt.Println(SaveAndMiss("abcdefghijklmnopqrstuvwyz", 3))
	fmt.Println(SaveAndMiss("", 3))
	fmt.Println(SaveAndMiss("hello you all ! ", 0))
	fmt.Println(SaveAndMiss("what is your name?", 0))
	fmt.Println(SaveAndMiss("go Exercise Save and Miss", -5))
}