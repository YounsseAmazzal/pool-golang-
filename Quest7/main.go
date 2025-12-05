package main

import (
	"fmt"
)

func isPalindrome(x int) bool {
    count:=0
    for _,i:range x{
        count=i%10
        i/10
    }
    if count==x{
        return true
    }
    return false

}
func main (){
    x:=121
    fmt.Println(isPalindrome())
}
