package main

import "fmt"

func checknum(num rune) bool {
	return num < '0' || num > '9'
}

func basicatoi(s string) int {
	v := 0
	for _, char := range s {
		v = v*10 + int(char-'0')
	}
	return v
}

func Atoi(s string) int {
	if len(s) == 0 {
		return 0
	}

	if len(s) >= 2 && ((s[0] == '-' && s[1] == '-') || (s[0] == '+' && s[1] == '+')) {
		return 0
	}

	sign := 1
	if s[0] == '-' {
		sign = -1
		s = s[1:]
	} else if s[0] == '+' {
		s = s[1:]
	}

	if len(s) == 0 {
		return 0
	}

	for _, char := range s {
		if checknum(char) {
			return 0
		}
	}

	number := basicatoi(s)
	return number * sign
}

func main() {
	fmt.Println(Atoi("12345"))
	fmt.Println(Atoi("0000000012345"))
	fmt.Println(Atoi("012 345"))
	fmt.Println(Atoi("Hello World!"))
	fmt.Println(Atoi("+1234"))
	fmt.Println(Atoi("-1234"))
	fmt.Println(Atoi("++1234"))
	fmt.Println(Atoi("--1234"))
}
