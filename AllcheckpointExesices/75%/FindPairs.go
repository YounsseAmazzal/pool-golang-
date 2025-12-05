package main 
import("fmt"
"os")
func trimspace(s string)string{
	res:=""
	for _,char:=range s{
		if char==' '{
			continue
		}
		res+=string(char)
	}
	return res
}
func validarr(s string)bool{
	runes:=trimspace(s)
	if len(runes)<2||runes[0]!='['||runes[len(runes)-1]!=']'{
		return false
	}
	// fmt.Println(len(runes))
	return true
}
func main (){
	argements:=os.Args
	if len(argements)!=2{
		fmt.Println("Invalid")
		return
	}
	arraystr:=argements[1]
	// targetnum:=argements[2]
	if !validarr(arraystr){
		fmt.Println(validarr(arraystr))
		fmt.Println("Invalid input")
		return 
	}
}
// $ go run . "[1, 2, 3, 4, 5]" "6"
// Pairs with sum 6: [[0 4] [1 3]]
// $ go run . "[-1, 2, -3, 4, -5]" "1"
// Pairs with sum 1: [[0 1] [2 3]]
// $ go run . "[1, 2, 3, 4, 5]" "10"
// No pairs found.
// $ go run . "[-1, -2, -3, -4, -5]" "-5"
// Pairs with sum -5: [[0 3] [1 2]]
// $ go run . "[1, 2, 3, 4, 20, -4, 5]" "2 5"
// Invalid target sum.
// $ go run . "[1, 2, 3, 4, 20, p, 5]" "5"
// Invalid number: p
// $ go run . "[1, 2, 3, 4" "5"
// Invalid input.
// $ go run . "1, 2, 3, 4" "5"
// Invalid input.
// $
