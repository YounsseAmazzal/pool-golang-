package main

import (
	"fmt"
)

func splitstring(summary string) []string {
	words := []string{}
	word := ""
	isnowword := false
	for _, char := range summary {
		if char == ' ' {
			if isnowword {
				words = append(words, word)
				word = ""
			}
		} else {
			word += string(char)
			isnowword = true
		}
	}
	return words

}
func ShoppingSummaryCounter(str string) map[string]int {
	itemscounter := make(map[string]int)
	items := splitstring(str)
	for _, item := range items {
		itemscounter[item]++
	}
	return itemscounter
}
func main() {

	summary := "Burger Water Carrot Coffee Water Water Chips Carrot Carrot Burger Carrot Water"
	// youn := splitstring(summary)
	// fmt.Print(youn)
	for index, element := range ShoppingSummaryCounter(summary) {
		fmt.Println(index, "=>", element)
	}
}

// Burger => 2$
// Water => 4$
// Carrot => 4$
// Coffee => 1$
// Chips => 1$
