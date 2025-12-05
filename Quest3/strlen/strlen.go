package main
import "fmt"
func StrLen(s string) int {
	count:=0
	for a:=0;a<=len(s)-1;a++{
		count++
	}
	return count
}
func main() {
	l := StrLen("Hello World!")
	fmt.Println(l)
}