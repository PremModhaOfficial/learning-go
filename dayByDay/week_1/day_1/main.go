package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Printf("Hello from Motadata\n")
	CurrantHour := time.Now().Hour()

	fmt.Printf("your name: ")
	var name string
	fmt.Scan(&name)

	fmt.Printf("Time is %v, %v %v", CurrantHour, func(b bool) string {
		if b {
			return "Good Morning"
		} else {
			return "Good Afternoon"
		}
	}(time.Now().IsDST()), name)
}
