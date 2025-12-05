package main

import (
	"fmt"
)

func snake_case(s string) string {
	newstring := ""
	newstring += string(s[0])
	for i := 1; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			newstring += "_" + string(s[i])
		} else {
			newstring += string(s[i])
		}
	}
	return newstring
}
func iscamelcase(s string) bool {
	for i := 0; i < len(s); i++ {
		if !(s[i] >= 'a' && s[i] <= 'z' || s[i] >= 'A' && s[i] <= 'Z') {
			return false
		} else if s[i] >= 'A' && s[i] <= 'Z' && s[i+1] >= 'A' && s[i+1] <= 'Z' {
			return false
		} else if s[len(s)-1] >= 'A' && s[len(s)-1] <= 'Z' {
			return false
		}
	}
	return true

}

func CamelToSnakeCase(s string) string {
	if len(s) == 0 {
		return ""
	}
	if !iscamelcase(s) {
		return s
	}
	return snake_case(s)
}
func main() {
	// fmt.Println(iscamelcase("helloWorld"))
	// fmt.Println(snake_case("HelloWorld"))

	fmt.Println(CamelToSnakeCase("HelloWorld"))
	fmt.Println(CamelToSnakeCase("helloWorld"))
	fmt.Println(CamelToSnakeCase("camelCase"))
	fmt.Println(CamelToSnakeCase("CAMELtoSnackCASE"))
	fmt.Println(CamelToSnakeCase("camelToSnakeCase"))
	fmt.Println(CamelToSnakeCase("hey2"))
}

// Hello_World
// hello_World
// camel_Case
// CAMELtoSnackCASE
// camel_To_Snake_Case
// hey2

// cameltosnakecase
// Instructions

// Write a function that converts a string from camelCase to snake_case.

//     If the string is empty, return an empty string.
//     If the string is not camelCase, return the string unchanged.
//     If the string is camelCase, return the snake_case version of the string.

// For this exercise you need to know that camelCase has two different writing alternatives that will be accepted:

//     lowerCamelCase
//     UpperCamelCase

// Rules for writing in camelCase:

//     The word does not end on a capitalized letter (CamelCasE).
//     No two capitalized letters shall follow directly each other (CamelCAse).
//     Numbers or punctuation are not allowed in the word anywhere (camelCase1).
