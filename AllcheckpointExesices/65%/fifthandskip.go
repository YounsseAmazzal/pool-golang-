package main
import("fmt")
// func skipe(s string)string{
// 	res:=""
// 	for i:=0 ;i<len(s)-1;i++{
// 		res+=string(s[i])
// 	}
// 	return res
// }
func chunkstring(s string)string{
	res:=""
	for i:=0 ;i<len(s);i++{
		if s[i]==' '{
			continue
		}
		res+=string(s[i])
	}
	return res

}
func FifthAndSkip(str string)string {
	if len(str)==0{
		return "\n"
	}
	if len(str)<5{
		return "invalid input"
	}
	newstr:=chunkstring(str)
	// newslice:=make([]string,0)
	res:=""
	target:=6
	count:=0
	// res+=string(newstr[0])
	for i:=0;i<len(newstr);i++{
		if (i+1)%target==0{
			// s:=skipe(res)
			// res=s
			// fmt.Println(res)
			// count++
			continue
			// skipe(res)
			// newslice=append(newslice, s)
			// res=""
		}
		res+=string(newstr[i])
		count++
		// fmt.Print(count)
		if count%5==0{
			res+=" "
			
			// res+=string(' ')
		}

		// res+=string(newstr[i])
		// fmt.Println(count)

		}

	
	return res
}
func main() {
	fmt.Println(FifthAndSkip("abcdefghijklmnopqrstuwxyz"))
	fmt.Println(FifthAndSkip("This is a short sentence"))
	fmt.Println(FifthAndSkip("1234"))
	fmt.Print(FifthAndSkip(""))

}
// abcde ghijk mnopq stuwx z$
// Thisi ashor sente ce$
// Invalid Input$