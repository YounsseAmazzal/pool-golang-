package main

import ("fmt")
	
func isinteger(char rune)bool{
	return char>='1'&&char<='9'
}
func BasicAtoi2(s string) int {
	count:=0
	for a:=0 ;a<len(s);a++{
		if isinteger(a)&& !a=0{

		}
	}
	if !isinteger(s){
		return 0
	}
}
func main() {
	fmt.Println(BasicAtoi2("12345"))
	fmt.Println(BasicAtoi2("0000000012345"))
	fmt.Println(BasicAtoi2("012 345"))
	fmt.Println(BasicAtoi2("Hello World!"))
}


