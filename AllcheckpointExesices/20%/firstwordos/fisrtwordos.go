package main

import (
	"fmt"
	"os"
)
func FirstWord(s string) string {
    if len(s)==0{
		return "\n"
	}
	res:=""
	for i:=0;i<len(s)-1;i++{
		if s[i]==' '{
			break
		}
		res+=string(s[i])
	}
	return res+"\n"
}
func main() {
	argements:=os.Args
	if  len(argements)!=2||len(argements)==0{
		return 
	}
		fmt.Print(FirstWord(argements[1]))
	
    // fmt.Print(FirstWord(""))
    // fmt.Print(FirstWord("hello   .........  bye"))
}
