package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"workers/work"
)

func main() {
	wp, err := work.NewPool(8, 6)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	wp.Start(ctx)

	for range 200 {
		task := work.NewTask(func() error {
			const url = "http://google.com"
			res, err := http.Get(url)
			if err != nil {
				return err
			}
			fmt.Printf("%s Returned status code %d\n", url, res.StatusCode)
			return nil
		}, func(err error) { fmt.Println(err) })

		wp.AddTask(task)
	}

	wp.Stop()
}
