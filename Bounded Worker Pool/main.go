package main

import (
	"log"
	"sync"
	"time"
)

type Job int

func main() {
	jobs := make(chan Job, 10)
	var wg sync.WaitGroup

	workerCount := 3

	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go worker(i, jobs, &wg)
	}

	for j := 1; j <= 10; j++ {
		jobs <- Job(j)
	}

	close(jobs)
	wg.Wait()
	log.Println("all jobs processed")
}

func worker(id int, jobs <-chan Job, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		log.Printf("worker %d processing job %d\n", id, job)
		time.Sleep(1 * time.Second)
	}
}
