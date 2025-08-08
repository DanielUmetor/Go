package main
import ("fmt")

func main () {
	// Basic Data Types
	var isActive bool = true
	var count int = 21
	var price float64 = 20.99 
	var message string = "Learning GO"

	fmt.Printf("Boolean: %t\n ", isActive)
	fmt.Printf("Interger: %d\n",count)
	fmt.Printf("Decimal:%.2f\n",price)
	fmt.Printf("String:%s\n", message)

	// \n used to display on a new line

	// Arrays
	var numbers []int = []int{1,2,3}
	fmt.Printf("Array: %v\n", numbers )

	// Slices (dynamic arrays)
	fruits := []string{"apple", "banana","orange"}
    fmt.Printf("Slice: %v\n ", fruits)

	// Maps (Key value pairs)
	ages := map[string] int {
		"Alice": 30,
		"Bob" : 21,
	}
	fmt.Printf("Map: %v\n", ages) 

	// Control structures
	if count > 40 

}
  