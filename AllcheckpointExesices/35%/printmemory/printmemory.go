package main

import (
	"fmt"
	
)

// func printhello(s string)rune{
// 	decimal:=0

//		for i:=0 ;i<len(s);i++{
//			decimal=decimal*16 +toHex()
//		}
//	}
func toHex(nb byte) string {
	hex := "0123456789abcdef"
	rus := make([]byte, 0)
	n := int(nb)
	if n == 0 {
		return "00"
	}
	for n > 0 {
		rus=append([]byte{hex[n%len(hex)]},rus...)
		n/=len(hex)
	}
	if len(rus)==1{
		rus=append([]byte{'0'},rus...)
	}
	return string(rus)
}
func PrintMemory(arr [10]byte) {
	for i := 0; i < len(arr); i++ {  
		fmt.Print(toHex(arr[i])," ")
		if (i+1)%4 == 0 {
			fmt.Println()
		}
	}
 fmt.Println()
	for _,bit:=range arr{
		if bit<' '||bit>'~'{
			bit='.'
			fmt.Print(string(bit))	
		}else{
			fmt.Print(string(bit))
		}
	}
}
func main() {
	PrintMemory([10]byte{'h', 'e', 'l', 'l', 'o', 16, 21, '*'})
}

// 68 65 6c 6c$
// 6f 10 15 2a$
// 00 00$
// hello..*..$
