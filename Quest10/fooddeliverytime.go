package main

import (
	"fmt"
)

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	// Define the menu with cooking times
	menu := map[string]food{
		"burger":  {preptime: 15},
		"chips":   {preptime: 10},
		"nuggets": {preptime: 12},
	}

	// Check if order exists in the menu
	item, exists := menu[order]
	if !exists {
		fmt.Println("404")
		return 0
	}

	// Return the preparation time
	return item.preptime
}

func main() {
	fmt.Println(FoodDeliveryTime("burger"))
	fmt.Println(FoodDeliveryTime("chips"))
	fmt.Println(FoodDeliveryTime("nuggets"))
	fmt.Println(FoodDeliveryTime("burger") + FoodDeliveryTime("chips") + FoodDeliveryTime("nuggets"))
}

//15$
// 10$
// 12$
// 37$
