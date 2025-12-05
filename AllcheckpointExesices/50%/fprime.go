package main

import (
	"fmt"
	"os"
)
func atoi(s string)int{
	v:=0
	for _,char:=range s{
		v=v*10+int(char-'0')
	}
	return v
}
func fprime(nb int){
	if nb<2{
		return 
	}
	factors:=[]int{}
	
}
func main() {
	argements := os.Args
	if len(argements)!=2{
		return
	}
	num:=atoi(argements[1])
	 fprime(num)
}
