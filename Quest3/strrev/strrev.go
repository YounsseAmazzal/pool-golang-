package main
import "fmt"
func StrRev(s string) string {
		res:=""
		for a:=len(s)-1;a>=0;a--{
			res+=string(s[a])
		}
		return res
}

func main() {
	s := "Hello World!"
	s = StrRev(s)
	fmt.Println(s)
}