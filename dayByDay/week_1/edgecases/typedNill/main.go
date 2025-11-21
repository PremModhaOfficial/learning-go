package main

import "fmt"

func main() {
	res := getPointer()
	if res != nil {
		fmt.Println("NIL")
	} else {
		fmt.Println("Not Nill")
	}

	if getNilPointer() == nil {
		fmt.Println("nil")
	}
}

func getNilPointer() any {
	return nil
}

func getPointer() any {
	var p *int = nil
	if p == nil {
		return nil
	}
	return p
}
