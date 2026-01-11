package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

type StockTicker struct {
	mu          sync.RWMutex
	subscribers map[int]chan int
}

func (st *StockTicker) Subscribe(clientID int) chan int {
	subscribe := make(chan int, 2)
	st.mu.Lock()
	st.subscribers[clientID] = subscribe
	st.mu.Unlock()
	return subscribe
}

func (st *StockTicker) Broadcast(price int) {
	st.mu.RLock()

	for i, ch := range st.subscribers {
		select {
		case ch <- price:
			fmt.Print("Success Message Sent\n")
		default:
			fmt.Printf("Buffer full, skipping a slow subscriber %d\n", i)
		}
	}

	st.mu.RUnlock()
}

func main() {

	ticker := &StockTicker{
		subscribers: make(map[int]chan int),
	}
	var wg sync.WaitGroup

	wg.Add(1)
	go func(clientID int) {
		defer wg.Done()
		clientA := ticker.Subscribe(clientID)

		for i := range clientA {
			data := i
			fmt.Printf("read by client A %d\n", data)
			time.Sleep(time.Millisecond * time.Duration(2))
		}

	}(1)

	wg.Add(1)
	go func(clientID int) {
		defer wg.Done()
		clientB := ticker.Subscribe(clientID)

		for i := range clientB {
			data := i
			fmt.Printf("read by client B %d\n", data)
			time.Sleep(time.Second * time.Duration(2))
		}
	}(2)

	go func() {
		for i := 0; i < 50; i++ {
			ticker.Broadcast(rand.IntN(1000))
			time.Sleep(100 * time.Millisecond)
		}
		fmt.Println("--- Generator Finished Sending ---")
	}()

	go func() {
		wg.Wait()
	}()
	time.Sleep(5 * time.Second)
	fmt.Println("Simulation Complete.")
}
