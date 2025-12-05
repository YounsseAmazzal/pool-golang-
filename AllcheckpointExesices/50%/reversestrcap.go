package main 
import("fmt"
"os")
func IsCapitalized(s rune)rune{
if s>='A'&&s<='Z'{
	s+=rune(32)
}else{
	return s
}
return s
}
// func a(s []string)string{
// 	res:=""
// 	for i:=
// }
func split(s string)[]string{
	result:=make([]string,0)
	word:=""
	isword:=false
	for _,char:=range s {
		char:=IsCapitalized(char)
		if char==' '{
			if isword{
				result = append(result, word)
				word=""
				isword=false
			}
		}else{
			word+=string(char)
			isword=true
		}
	}
	if word!=""{
		result = append(result, word)

	}
	return result
	
}
func lastwordupper(s string)string{
	runes:=[]rune(s)
	if runes[len(runes)-1]>='a'&&runes[len(runes)-1]<='z'{
		runes[len(runes)-1]-=32
	}
	return string(runes)
}
// func split(s string)string{
// 	// res:=make([]string,0)
// 	res:=""
// 	for _,char:=range s {
// 		if char>='A'&&char<='Z'{
// 			res+=string(char+32)
// 		}else{
// 			res+=string(char)
// 		}
// 	}
// 	runes:=[]rune(res)
// 	for i:=0;i<len(runes);i++{
// 		if res[i]==' '{
// 			// fmt.Println(runes[i-1])

// 			runes[i-1]-=rune(32)
// 			// fmt.Println(runes[i-1])
			
// 		}
// 	}
// 	if len(runes)!=0{
// 		runes[len(runes)-1]-=rune(32)
// 	}
// 	return string(runes)
// }
func main (){
	if len(os.Args)<2{
		return 
	} 
	argements:=os.Args[1:]
	for i:=0 ;i<len(argements);i++{
		words:=split(argements[i])
		for i:=0 ;i<len(words);i++{
			if i>0{
				fmt.Print(" ")
			}
			fmt.Print(lastwordupper(words[i]))
		}
	fmt.Println()
	}
}

// $ go run . "First SMALL TesT" | cat -e
// firsT smalL tesT$
// $ go run . "SEconD Test IS a LItTLE EasIEr" "bEwaRe IT'S NoT HARd WhEN " " Go a dernier 0123456789 for the road e" | cat -e
// seconD tesT iS A littlE easieR$
// bewarE it'S noT harD wheN $
//  gO A dernieR 0123456789 foR thE roaD E$
// $ go run .
// $