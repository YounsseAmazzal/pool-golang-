package main

import (
	"fmt"
)

func player(s []int) string {
	newstring := ""
	// noslice := true
	for _, char := range s {
		newstring += string(char + '0')
		if char != s[len(s)-1] {
			newstring += ","
		}
	}

	return newstring
}
func DealAPackOfCards(deck []int) {
	player1 := []int{}
	player2 := []int{}
	player3 := []int{}
	player4 := []int{}
	players := 4
	for i, card := range deck {
		switch i % players {
		case 0:
			player1 = append(player1, card)

		case 1:
			player2 = append(player2, card)
		case 2:
			player3 = append(player3, card)
		case 3:
			player4 = append(player4, card)

		}

	}
	player := player(player1)

	fmt.Println("player 1:", player)
	fmt.Println("player 2:", player)
	fmt.Println("player 3:", player)
	fmt.Println("player 4:", player)

}

func main() {
	deck := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	DealAPackOfCards(deck)
}

// $ go run . | cat -e
// Player 1: 1, 2, 3$
// Player 2: 4, 5, 6$
// Player 3: 7, 8, 9$
// Player 4: 10, 11, 12$
// $
