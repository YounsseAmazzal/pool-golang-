package main

import (
	"fmt"
)

func PodiumPosition(podium [][]string) [][]string {
	result := [][]string{}
	for i := len(podium) - 1; i >= 0; i-- {
		result = append(result, podium[i])
	}
	return result
}

func main() {

	p4 := []string{"4th Place"}
	p3 := []string{"3rd Place"}
	p2 := []string{"2nd Place"}
	p1 := []string{"1st Place"}

	position := [][]string{p4, p3, p2, p1}
	fmt.Println(PodiumPosition(position))
}

//[[1st Place] [2nd Place] [3rd Place] [4th Place]]$
