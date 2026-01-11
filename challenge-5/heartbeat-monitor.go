package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {

	heartbeat := make(chan time.Time)

	var wg sync.WaitGroup

	wg.Add(1)
	// worker goroutine (sending pulse)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(500 * time.Millisecond)
		count := 0

		for {

			t := <-ticker.C

			select {
			case heartbeat <- t:
				fmt.Printf("Pulse Sent %d", count+1)
				count++
			default:
				fmt.Print("No monitor listening")
				return
			}

			if count == 3 {
				fmt.Print("Freezing for 2 second")
				time.Sleep(2 * time.Second)
			}

			if count == 6 {
				close(heartbeat)
				return
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case _, ok := <-heartbeat:
				if !ok {
					return
				}
				fmt.Println("Healthy")

			case <-time.After(800 * time.Millisecond):
				fmt.Println("worker stopped responding")
				return
			}
		}
	}()

	wg.Wait()

}
