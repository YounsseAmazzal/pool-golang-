package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	lengh := len(os.Args)
	if lengh > 2 {
		fmt.Println("Too many arguments")
		return
	} else if lengh < 2 {
		fmt.Println("File name missing")
		return
	}
	younsse, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("this is Error:", err)
	}
	buffer := make([]byte, 15)
	content, err := younsse.Read(buffer)
	if err != nil && err != io.EOF { //end of file
		fmt.Println("there is error while read file:")
		return
	}
	fmt.Println(string(buffer[:content]))
}

//in this exercise should take care about return cause
//$ go run .
// File name missing
// $ echo 'Almost there!!' > quest8.txt
// $ go run . quest8.txt main.go
// Too many arguments
// $ go run . quest8.txt
// Almost there!!
