package main

import "fmt"

func main() {
	a := []int{1, 2, 3}
	b := make([]int, 1) // Create a new slice
	copy(b, a[:1])      // Copy data from a

	fmt.Println("Before append:")
	fmt.Println("a:", a) // [1, 2, 3]
	fmt.Println("b:", b) // [1]

	b = append(b, 99)

	fmt.Println("\nAfter append:")
	fmt.Println("a:", a) // [1, 2, 3] - unchanged!
	fmt.Println("b:", b) // [1, 99]
}
