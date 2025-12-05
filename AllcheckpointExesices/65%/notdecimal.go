package main

import (
	"fmt"
)
func checkpoint(dec string)bool{
	decpoint := 0
	for _,char:=range dec{
		if char=='.'{
			decpoint++
			continue
		}
		if decpoint>1{
			return false
		}
	}
	return true
	
}
// func atoi(dec string)int{
// 	if dec==0{
// 		return 0
// 	}
// 	sign:=1
// 	if dec[0]=="-"{
// 		sign=-1
// 		return  
// 	}
// 	decpoint:=0
// 	for i:=0;i<len(dec);i++{
// 		if dec[i]=='.'{
// 			decpoint++
// 		}
// 	}
// 	res:=""
// 	if decpoint==0{
// 		return false
// 	}
// 	if decpoint==1{
// 		for i := 0; i < len(dec); i++ {
// 			if dec[i]=='.' {
// 				res+=string(dec)
// 			}
// 		}
// 	}
// 	if len(res)==1&&res[0]==0{
// 		return false
// 	}
	
// }
func invalidinpot(dec string)bool{
	for _,char:=range dec{
		if char=='.'||char=='-'{
			continue
		}
		if char<'0'||char>'9'{
			return false
		}
	}
	return true
}
func NotDecimal(dec string) string {
	if dec==""{
		return "\n"
	}
	if !invalidinpot(dec){
		return dec+"\n"
	}
	if !checkpoint(dec){
		return dec+"\n"
	}
	res:=""
	for _,char:=range dec {
		if char=='.'{
			continue
		}
		res+=string(char)
	}
	return res+"\n"
}
func main() {
	fmt.Print(NotDecimal("10..0"))
	fmt.Print(NotDecimal("10.0"))

	fmt.Print(NotDecimal("0.1"))
	fmt.Print(NotDecimal("174.2"))
	fmt.Print(NotDecimal("0.1255"))
	fmt.Print(NotDecimal("1.20525856"))
	fmt.Print(NotDecimal("-0.0f00d00"))
	fmt.Print(NotDecimal(""))
	fmt.Print(NotDecimal("-19.525856"))
	fmt.Print(NotDecimal("1952"))
}

// $ go run .  | cat -e
// 1$
// 1742$
// 1255$
// 120525856$
// -0.0f00d00$
// $
// -19525856$
// 1952$
