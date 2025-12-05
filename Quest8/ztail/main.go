package main

import (
	"fmt"
	"io"
	"os"
)

func parseNumBytes(arg string) (int, error) {
	numBytes := 0
	for _, c := range arg {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("Error: <num_bytes> must be a positive integer")
		}
		numBytes = numBytes*10 + int(c-'0')
	}
	if numBytes <= 0 {
		return 0, fmt.Errorf("Error: <num_bytes> must be a positive integer")
	}
	return numBytes, nil
}

func TailC(filename string, numBytes int) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return err
	}

	size := stat.Size()
	if int64(numBytes) > size {
		numBytes = int(size)
	}

	position := size - int64(numBytes)
	if position < 0 {
		position = 0
	}

	_, err = file.Seek(position, io.SeekStart)
	if err != nil {
		return err
	}

	buf := make([]byte, numBytes)
	_, err = file.Read(buf)
	if err != nil && err != io.EOF {
		return err
	}

	fmt.Print(string(buf))
	return nil
}

func main() {
	if len(os.Args) < 4 || os.Args[1] != "-c" {
		fmt.Fprintln(os.Stderr, "Usage: go run script.go -c <num_bytes> <file1> [file2 ...]")
		os.Exit(1)
	}

	numBytes, err := parseNumBytes(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	files := os.Args[3:]
	hasError := false

	for i, file := range files {
		if len(files) > 1 {
			if i > 0 {
				fmt.Println()
			}
			fmt.Printf("==> %s <==\n", file)
		}

		if err := TailC(file, numBytes); err != nil {
			fmt.Fprintln(os.Stderr, err)
			hasError = true
		}
	}

	if hasError {
		os.Exit(1)
	}
}

//Normal cases
// $ go run . -c 4 file1.txt
// xyz
// $ go run . -c 4 file1.txt file2.txt
// ==> file1.txt <==
// xyz

// ==> file2.txt <==
// xyz
// $

// error cases
// $ go run . -c 4 file1.txt nonexisting1.txt file2.txt nonexisting2.txt
// ==> file1.txt <==
// xyz
// open nonexisting1.txt: no such file or directory

// ==> file2.txt <==
// xyz
// open nonexisting2.txt: no such file or directory
// $ echo $?
// 1
// $
