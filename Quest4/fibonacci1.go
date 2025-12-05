package main

import "fmt"

func zb(char rune) bool {
	return char >= 'a' && char <= 'z'
}
func extractDigits(s string) (string, int) {
	digits := ""
	sign := 1
	founddigits := false
	for _, char := range s {
		if (char == '+' || char == '-') && !founddigits {
			if char == '-' {
				sign = -1
			}
		}
		if zb(char) {
			digits += string(char)
			founddigits = true
		}
	}
	return digits, sign
}
func TrimAtoi(s string) int {
	count := 0
	digits, sign := extractDigits(s)
	for _, char := range digits {
		count = count*10 + int(char-'0')
	}
	return count * sign
}
func main() {
	fmt.Println(TrimAtoi("12345"))
	fmt.Println(TrimAtoi("str123ing45"))
	fmt.Println(TrimAtoi("012 345"))
	fmt.Println(TrimAtoi("Hello World!"))
	fmt.Println(TrimAtoi("sd+x1fa2W3s4"))
	fmt.Println(TrimAtoi("sd-x1fa2W3s4"))
	fmt.Println(TrimAtoi("sdx1-fa2W3s4"))
	fmt.Println(TrimAtoi("sdx1+fa2W3s4"))
}