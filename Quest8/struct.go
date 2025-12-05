package main

import (
	"fmt"
)

type Person struct {
	Name  string
	Age   int
	Email string
}

func main() {
	// 	//Using Named Fields
	// 	younsse := Person{
	// 		Name:  "younsse",
	// 		Age:   23,
	// 		Email: "yiuom@gmail.com",
	// 	}
	// 	fmt.Println(younsse)
	// 	// Without Field Names (Order Matters)
	// 	anas := Person{"anas", 21, "naddd@gmail.go"}
	// 	fmt.Println(anas)
	// 	//Using new Keyword (Returns a Pointer)
	// 	ahmed := new(Person)
	// 	ahmed.Name = "amine"
	// 	ahmed.Age = 23
	// 	ahmed.Email = "amine@gmail.ma"
	// 	fmt.Println(*ahmed)
	//
	ihsai := map[string]Person{
		"anas":    {Name: "Anas", Age: 21, Email: "naddd@gmail.go"},
		"younsse": {Name: "Younsse", Age: 23, Email: "yiuom@gmail.com"},
		"ahmed":   {Name: "Ahmed", Age: 25, Email: "ahmed@gmail.com"},
	}
	fmt.Print(ihsai)

}
