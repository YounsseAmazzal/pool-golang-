package main

import (
	"fmt"
	"os"
)
func wdmatch(s,v string)bool{
	if len(v)==0 ||len(s)==0{
		return false
	}
	i,j:=0,0
	
	for i<len(s)&&j<len(v){
		if s[i]==v[j]{
			i++
		}
		j++
		
	}
	return i==len(s)

}
func main(){
	if len(os.Args)!=3{
		return
	}
	s1:=os.Args[1]
	s2:=os.Args[2]
	if wdmatch(s1,s2){
		fmt.Println(s1)
	}
	
}
// $ go run . 123 123
// 123
// $ go run . faya fgvvfdxcacpolhyghbreda
// faya
// $ go run . faya fgvvfdxcacpolhyghbred
// $ go run . error rrerrrfiiljdfxjyuifrrvcoojh
// $ go run . "quarante deux" "qfqfsudf arzgsayns tsregfdgs sjytdekuoixq "
// quarante deux
// $ go run .
// $