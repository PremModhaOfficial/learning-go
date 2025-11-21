package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int, 2)

	ch <- 2
	ch <- 2
	close(ch)

	fmt.Println("Reading from closed chan")

	for {
		select {
		case val, ok := <-ch:
			if !ok {
				fmt.Println("can clossed")
				break
			}
			fmt.Println(val)
		case <-time.After(1 * time.Second):
			return
		}
	}
}
