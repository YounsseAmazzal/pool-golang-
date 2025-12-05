package main

import (
	"fmt"
)
func isnegative(num int,lengh int)int{
	if num<0{
		num=lengh+num
	}
	if num < 0 {
		num = 0
	} else if num >= lengh {
		num = lengh - 1
	}
	return num
}
func Slice(a []string, nbrs ...int) []string {
	for _,char:=range nbrs{
		if char==0{
			return []string(nil)
		}
	}
	result:=make([]string,0)
	num1:=isnegative(nbrs[0],len(a))
	num2:=len(a)
	if len(nbrs)>1{
		num2=isnegative(nbrs[1],len(a))
	}
	for i:=num1;i<num2;i++{
		result = append(result, a[i])
	}
	return result
}
func main() {
	a := []string{"coding", "algorithm", "ascii", "package", "golang"}
	fmt.Printf("%#v\n", Slice(a, 1))
	fmt.Printf("%#v\n", Slice(a, 2, 4))
	fmt.Printf("%#v\n", Slice(a, -3))
	fmt.Printf("%#v\n", Slice(a, -2, -1))
	fmt.Printf("%#v\n", Slice(a, 2, 0))
}

// []string{"algorithm", "ascii", "package", "golang"}
// []string{"ascii", "package"}
// []string{"ascii", "package", "golang"}
// []string{"package"}
// []string(nil)
