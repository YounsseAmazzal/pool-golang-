package main 
import("os" 
"fmt")
func maping(s string)map[rune]bool{
 	res:=make(map[rune]bool)
	for _,char:=range s {
		res[char]=true
	}
	return res
}
func inter(s string,s2 string)string{
	s2map:=maping(s2)
	found:=make(map[rune]bool)
	res:=""
	for _,char:=range s{
		if s2map[char]&&!found[char]{
			res+=string(char)
			found[char]=true
		}
	}
	return res
}
func main () {
	argements:=os.Args
	if len(argements)!=3{
		return 
	}
	s1:=argements[1]
	s2:=argements[2]
	fmt.Println(inter(s1,s2))
}
// $ go run . "padinton" "paqefwtdjetyiytjneytjoeyjnejeyj"
// padinto
// $ go run . ddf6vewg64f  twthgdwthdwfteewhrtag6h4ffdhsd
// df6ewg4
// $