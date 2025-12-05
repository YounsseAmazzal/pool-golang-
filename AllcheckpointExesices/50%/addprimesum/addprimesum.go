package main

import (
	"fmt"
	"os"
)
func Itoa(nb int)string{
	if nb==0{
		return "0"
	}
	var res []rune 
	for nb>0{
		res=append([]rune{rune(nb%10)+'0'},res...)
		nb/=10
	}
	return string(res)
}
func checkifnegatigve(s string)bool{
	if s==""{
		return false
	}
	for _,char:=range s{
		if char=='-'{
			return false
		}
	}
	return true
}
func countPrim(s string)int{
	count:=0
	for _,char:=range s{
		if !(char>='0'&&char<='9'){
			return 0
		}
		count=count*10+int(char-'0')
	}
	return count
}
func Prime(nb int) bool {
	if nb<2{
		return false
	}
	if nb==2||nb==3{
		return true
	}
	if nb%2 == 0 {
		return false
	}
	for i:=3;i*i<=nb;i++{
		if nb%i==0{
			return false
		}
	}
	return true
}
func IsPrime(s int)int{
	counter:=0
	for i:=s;i>=0;i--{
		if Prime(i){
			counter+=i
		}
	}
	return counter
}
func main() {
	if len(os.Args)==1{
		fmt.Println("0")
		return
	} 
	if len(os.Args)!=2{
			fmt.Println("0")
			return
	} 
	argements := os.Args[1]
	if !checkifnegatigve(argements){
		fmt.Println("0")
		return
	}
	num:=countPrim(argements)
	if num==0{
		fmt.Println("0")
		return
	}
	counter:=IsPrime(num)
	result:=Itoa(counter)
	fmt.Println(result)


}
// $ go run . 5
// 10
// $ go run . 7
// 17
// $ go run . -2
// 0
// $ go run . 0
// 0
// $ go run .
// 0
// $ go run . 5 7
// 0
// $