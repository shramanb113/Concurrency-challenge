package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Job struct {
	ID       int
	TaskName string
}

type Result struct {
	JobID    int
	WorkerID int
}

func main() {

	jobs := make(chan Job, 10)
	results := make(chan Result)
	var wg sync.WaitGroup

	for w := 1; w <= 3; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for job := range jobs {
				time.Sleep(time.Millisecond * time.Duration(rand.Intn(91)+10))
				results <- Result{JobID: job.ID, WorkerID: workerID}
			}
		}(w)
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	go func() {
		for i := 0; i < 20; i++ {
			jobs <- Job{ID: i, TaskName: "Task"}
		}
		close(jobs)
	}()

	for res := range results {
		fmt.Printf("Worker %d finished Job %d\n", res.WorkerID, res.JobID)
	}

	fmt.Println("All work complete. Factory shutting down.")

}
