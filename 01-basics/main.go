package main

import ("fmt")

func main() {
	fmt.Println("Hello World")   //always add fmt to display

	// Variables 
	var name string = "Go Programmer"
	age:= 21 //short declaration for variables

	fmt.Printf("Name: %s , Age : %d\n", name, age)

	// Constants
	const pi = 3.14159
	fmt.Printf("Pi : %.2f\n", pi)

}
