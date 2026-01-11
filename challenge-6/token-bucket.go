package main

import (
	"fmt"
	"sync"
	"time"
)

// token-bucket algorithm which is used to make a rate limiter algorithm
func main() {
	tokens := make(chan time.Time, 3)

	var wg sync.WaitGroup

	go func() {
		ticker := time.NewTicker(time.Second * time.Duration(2))

		for t := range ticker.C {
			select {
			case tokens <- t:
				fmt.Printf("Pushed into the buffer\n")
			default:
				fmt.Printf("Buffer Full cutie\n")
			}
		}
	}()

	for i := 1; i <= 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-tokens
			fmt.Printf("Request processed %d at %s\n", id, time.Now())
		}(i)
	}

	for i := 0; i < 3; i++ {
		tokens <- time.Now()
	}

	wg.Wait()

}
