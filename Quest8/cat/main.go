package main

import (
	"fmt"
	"os"
)

func cat(str string) {
	file, err := os.Open(str)
	if err != nil {
		fmt.Print("Error: ", err.Error())
		file.Close()
		os.Exit(1)
	}
	arr := make([]byte, 1024)
	file.Read(arr)
	fmt.Println(string(arr))
	file.Close()

}
func scan() {
	r := ""
	fmt.Scan(&r)
	fmt.Print(r)
}
func main() {
	if len(os.Args) == 1 {
		scan()
	}
	arr := os.Args[1:]
	for i := 0; i < len(arr); i++ {
		cat(string(arr[i]))
	}
}

// $ echo '"Programming is a skill best acquired by practice and example rather than from books" by Alan Turing' > quest8.txt
// $ cat <<EOF> quest8T.txt
// "Alan Mathison Turing was an English mathematician, computer scientist, logician, cryptanalyst. Turing was highly influential in the development of theoretical computer science, providing a formalisation of the concepts of algorithm and computation with the Turing machine, which can be considered a model of a general-purpose computer. Turing is widely considered to be the father of theoretical computer science and artificial intelligence."
// EOF

//the sacend thing
// $ go run . abc
// ERROR: open abc: no such file or directory
// exit status 1

// $ go run . quest8.txt
// "Programming is a skill best acquired by pratice and example rather than from books" by Alan Turing
// $ go run . quest8.txt abc
// "Programming is a skill best acquired by pratice and example rather than from books" by Alan Turing
// ERROR: open abc: No such file or directory
// $ cat quest8.txt | ./cat
// "Programming is a skill best acquired by pratice and example rather than from books" by Alan Turing

//this the first procces you should handled
// $ go run .
// Hello
// Hello
// ^C

// $ go run . quest8.txt quest8T.txt
// "Programming is a skill best acquired by pratice and example rather than from books" by Alan Turing
// "Alan Mathison Turing was an English mathematician, computer scientist, logician, cryptanalyst. Turing was highly influential in the development of theoretical computer science, providing a formalisation of the concepts of algorithm and computation with the Turing machine, which can be considered a model of a general-purpose computer. Turing is widely considered to be the father of theoretical computer science and artificial intelligence."
// $
