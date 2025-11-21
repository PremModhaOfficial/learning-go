package main

import (
	"fmt"
	"reflect"
)

func main() {
	okPrimitive()
	okReflect()
	problem()
}

func okReflect() {
	fmt.Println("USE REFLECTION")
	var i1 interface{} = []int{1}
	var i2 interface{} = []int{1}

	fmt.Println("i1:", i1)
	fmt.Println("i2:", i2)

	// NOTE: Use reflect.DeepEqual for uncomparable types
	if reflect.DeepEqual(i1, i2) {
		fmt.Println("Equal")
	} else {
		fmt.Println("Not equal")
	}
}

func problem() {
	fmt.Println("SLIESE IS NOT COMPARABLE")
	var i1 any = []int{1}
	var i2 any = []int{1}

	fmt.Println("i1:", i1) // [1]
	fmt.Println("i2:", i2) // [1]
	fmt.Println("About to compare...")

	if i1 == i2 { //  PANIC!
		fmt.Println("Equal")
	} else {
		fmt.Println("Not equal")
	}
}

func okPrimitive() {
	fmt.Println("COMPARE THE COMPARABLE TYPES ONLY")
	var i1 any = 42 // int is comparable
	var i2 any = 42

	fmt.Println("i1:", i1)
	fmt.Println("i2:", i2)

	if i1 == i2 { // Works fine
		fmt.Println("Equal")
	} else {
		fmt.Println("Not equal")
	}
}
