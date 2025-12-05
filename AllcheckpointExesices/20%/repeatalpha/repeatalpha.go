package main 
import("fmt"
"os")
func repeatAlpha(s string) string {
	result:=""
	repeat := 1
	for _, char := range s {
		
		if char >= 'a' && char <= 'z' {
			repeat = int(char - 'a' + 1)
		} else if char >= 'A' && char <= 'Z' {
			repeat = int(char - 'A' + 1)
		}
		
		for i := 0; i < repeat; i++ {
			result += string(char)
		}
	}
	
	return result

}
func main (){
	argements:=os.Args
	if len(argements)!=2{
		fmt.Println()
		return
	}
	fmt.Println(repeatAlpha(argements[1]))
	
}