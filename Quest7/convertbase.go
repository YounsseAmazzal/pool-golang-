package main

import (
	"fmt"
)

func creatmapbaseFrom(baseFrom string) map[rune]int {

	charmap := make(map[rune]int)
	for i, char := range baseFrom {
		charmap[char] = i
	}
	return charmap
}
func toDicimal(nbr string, baseFrom string, charmap map[rune]int) int {
	decimal := 0
	for _, char := range nbr {
		digit, exist := charmap[char]
		if !exist {
			panic("is invalid character in nbr to given baseFrom ")
		}
		decimal = decimal*len(baseFrom) + digit
	}
	return decimal

}
func fromDecimal(decimal int, baseTo string) string {
	if decimal == 0 {
		return string(baseTo[0])
	}
	result := ""
	for decimal > 0 {
		remainder := decimal % len(baseTo)
		result = string(baseTo[remainder]) + result
		decimal /= len(baseTo)
	}
	return result
}
func ConvertBase(nbr, baseFrom, baseTo string) string {
	chartodigit := creatmapbaseFrom(baseFrom)
	decimal := toDicimal(nbr, baseFrom, chartodigit)
	return string(fromDecimal(decimal, baseTo))
}
func main() {
	result := ConvertBase("101011", "01", "0123456789")
	fmt.Println(result)
}
