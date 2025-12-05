package main

import (
	"fmt"
	"os"
	// "os"
)
func isprime(nb int)bool{
    if nb<=1{
        return false 
    }
    // sum:=0
    for i:=2;i*i<=nb;i++{
        if nb%i==0{
            return false
        }

    }
    return true

}
func afterprime(nb int)int{
    sum:=0
    // theprime:=0
    for i:=0;i<=nb;i++{
        if isprime(i){
            sum+=i
            // fmt.Print(i)
        }
    }
    return sum
}
func Atoa(nb string)int{
    if nb[0]=='-'{
        return 0
    }
    if nb==""{
        return 0
    }
    v:=0
    for i:=0;i<len(nb);i++{
        v=v*10+int(nb[i]-'0')
    }
    return v
}
func main(){
    argments:=os.Args
    if len(argments)!=2{
        // fmt.Print(len(argments))
        fmt.Println(0)
        return 
    }
    nb:=Atoa(argments[1])
    fmt.Println(afterprime(nb))
    // fmt.Print(Atoa(argments[1]))


}
	// fmt.Print(res[1])
	
