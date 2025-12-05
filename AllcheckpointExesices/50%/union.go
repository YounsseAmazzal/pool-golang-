package main 
import("fmt"
"os")
func charmap(s string)map[rune]bool{
	charmap:=make(map[rune]bool)
	for _,char:=range s{
		charmap[char]=true
	}
	return charmap
}
func union(s1,s2 string)string{
	charmap1:=charmap(s1)
	charmap2:=charmap(s2)
	result:=make(map[rune]bool)
	word:=""
	for _,char:=range s1{
		if charmap1[char]&& !result[char]{
			word+=string(char)
			
			result[char]=true
		}
	}
	// result1:=make(map[rune]bool)
	for _, char := range s2 {
        if charmap2[char]&& !result[char]{
            word += string(char)
            result[char] = true
          
        }
    }
	return word
}
func main (){
	argements:=os.Args
	if len(argements)!=3{
		fmt.Println()
		return
	}
	s1:=argements[1]
	s2:=argements[2]
	fmt.Print(union(s1,s2))
}
// $ go run . zpadinton paqefwtdjetyiytjneytjoeyjnejeyj | cat -e
// zpadintoqefwjy$
// $
// $ go run . ddf6vewg64f gtwthgdwthdwfteewhrtag6h4ffdhsd | cat -e
// df6vewg4thras$
// $
// $ go run . rien "cette phrase ne cache rien" | cat -e
// rienct phas$
// $
// $ go run . | cat -e
// $
// $ go run . rien | cat -e
// $