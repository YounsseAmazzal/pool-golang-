package main

import ("os" 

"fmt")

// func compare(s,d string)string{
// for i := 0; i < len(s); i++ {
// 	if string(s[i])==(d){
// 		return string(s[i])
// 	}

// }

// }
func main() {
	argements := os.Args[1:]
	if len(argements) != 3 {
		return
	}	
	check:=false
	s:=[]rune(argements[0])
	for i:=0 ;i<len(s);i++{
		if s[i]==rune(argements[1][0]){
			s[i]=rune(argements[2][0])
			check=true
		}
	}
	if check{
		fmt.Println(string(s))
	}else{
		fmt.Println(argements[0])
	}
}
// $ go run . "hella there" "a" "o"
// hello there
// $ go run . "hallo thara" "a" "e"
// hello there
// $ go run . "abcd" "z" "l"
// abcd
// $ go run . "something" "a" "o" "b" "c"
// $