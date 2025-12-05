package main

import ("os"
"fmt")
func hiddep(s1,s2 string)bool{
	i,j:=0,0
	for i<len(s1)&&j<len(s2){
		if s1[i]==s2[j]{
			i++
		}
		j++
	}
	return i==len(s1)
}
func main() {
	argements := os.Args
	if len(argements)!=3{
		return 
	}
	s1:=argements[1]
	s2:=argements[2]
	if s1==""{
		fmt.Println(1)
		return 
	}
	if hiddep(s1,s2){
		fmt.Println(1)
	}else{
		fmt.Println(0)
	}

}
// $ go run . "fgex.;" "tyf34gdgf;'ektufjhgdgex.;.;rtjynur6" | cat -e
// 1$
// $ go run . "abc" "2altrb53c.sse" | cat -e
// 1$
// $ go run . "abc" "btarc" | cat -e
// 0$
// $ go run . "DD" "DABC" | cat -e
// 0$
// $ go run .
// $
