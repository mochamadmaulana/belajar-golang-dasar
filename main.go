package main

import "fmt"

func main() {
	var name = "Maulana"
	age := 27

	fmt.Println(name)
	
	name = "Diganti"
	fmt.Println(name)
	fmt.Println(age)

	// Multiple variable
	var (
		firstName = "Mochamad"
		lasName = "Maulana"
	)

	fmt.Println(firstName)
	fmt.Println(lasName)
}