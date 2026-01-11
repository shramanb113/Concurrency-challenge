package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
)

type Ratelimiter struct {
	mu        sync.Mutex
	userIdMap map[string]int
}

func main() {

	rl := &Ratelimiter{
		userIdMap: make(map[string]int),
	}

	var wg sync.WaitGroup

	for range 100 {
		userId := fmt.Sprintf("%d", rand.IntN(10))
		wg.Add(1)
		go func(id string) {
			defer wg.Done()

			for range 100 {
				rl.mu.Lock()
				rl.userIdMap[userId]++
				rl.mu.Unlock()
			}
		}(userId)
	}
	wg.Wait()

	total := 0
	for _, count := range rl.userIdMap {
		total += count
	}
	fmt.Println("Total processed:", total)

}
