package main

import (
	"fmt"
	"time"
)

func main() {
	worker(make(chan struct{}))
}

func worker(stopCh chan struct{}) {
	var timeoutCh <-chan time.Time // nil by default

	for {
		select {
		case <-stopCh:
			return
		// NOTE: turn this cannel On by assining a value
		// SO nill cannels are always in a diabled select case
		case <-timeoutCh: // This case is DISABLED (nil channel never ready)
			fmt.Println("Timeout!")
		}
	}
}
