package main

import "fmt"

func QuadA(x, y int) {
    if x<=0 && y<=0{
        return 
    }
    for a := 0; a < y; a++ { 
        for b := 0; b < x; b++ {
            if a == 0 && b == 0 {
                fmt.Print("O")
            }else if a == 0 && b == x-1 {
                fmt.Print("O")
            }else if a == y-1&& b == x-1 {
                fmt.Print("O")
            }else if b == 0 && a == y-1{ 
                fmt.Print("O")
            }else if a == 0 || a == y-1{
                if b > 0 && b < x {
                    fmt.Print("-")
                }
            }else if b == 0 || b == x-1{
                fmt.Print("|")
            }else {
                fmt.Print(" ")
            }
        }

        fmt.Println()
    }
}
func main() {
	QuadA(3, 5)
}
