package main

import (
	"fmt"
)

func split(s string) []string {
words:=make([]string,0)
word:=""
inword:=false
for _,char:=range s{
	if char==' '{
		if inword{
			words=append(words, word)
			word=""
			inword =false
		}
	}else{
		word+=string(char)
		inword=true
	}
}
if len(word)!=0{
	words=append(words, word)
}
return words
}
// func firstword(char rune) bool {
// 	return ! (char >= 'a' && char <= 'z') 
// }

func IsCapitalized(s string) bool {
	if len(s)==0{
		return false
	}
	newstring:=split(s)
	for _,char:=range newstring{
		if char[0]>='a'&&char[0]<='z'{
			return false
		}
	}
	return true
}
func main() {
	fmt.Println(IsCapitalized("Hello! How are you?"))
	fmt.Println(IsCapitalized("Hello How Are You"))
	fmt.Println(IsCapitalized("Whats 4this 100K?"))
	fmt.Println(IsCapitalized("Whatsthis4"))
	fmt.Println(IsCapitalized("!!!!Whatsthis4"))
	fmt.Println(IsCapitalized(""))
}

// false
// true
// true
// true
// true
// false
