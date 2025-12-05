package main

import (
	"fmt"
	
)
func Itoa(s int)string{
	if s==0{
		return ""
	}
	negative:=false
	if s<0{
		negative=true
		s=-s
	}
	runes:=[]rune{}
	for s>0{
		runes=append([]rune{rune(s%10)+'0'},runes...)
		s/=10
	}
	if negative{
		runes=append([]rune{'-'},runes...)
	}
	return string(runes)
}
func ZipString(s string) string {
	if len(s)==0{
		return ""
	}
	result:=""
	count:=1
	lastchar:=s[0]
	for i:=1;i<len(s);i++{
		if s[i]==lastchar{
			count++
		}else{
			result+=Itoa(count)+string(lastchar)
			lastchar=s[i]
			count=1
		}
	}
	result+=Itoa(count)+string(lastchar)
	return result
}
func main() {
	fmt.Println(ZipString("YouuungFellllas"))
	fmt.Println(ZipString("Thee quuick browwn fox juumps over the laaazy dog"))
	fmt.Println(ZipString("Helloo Therre!"))
}



// // $ go run .
// 1Y1o3u1n1g1F1e4l1a1s
// 1T1h2e1 1q2u1i1c1k1 1b1r1o2w1n1 1f1o1x1 1j2u1m1p1s1 1o1v1e1r1 1t1h1e1 1l3a1z1y1 1d1o1g
// 1H1e2l2o1 1T1h1e2r1e1!