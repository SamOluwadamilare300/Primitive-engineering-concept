// Fan-Out-Fan-In Concurrency Pattern

package main

import (
	
	"log"
	"time"
)

func main() {
	jobs := []int{1, 2, 3, 4, 5}
	results := make(chan int)

	for _, job := range jobs {
		go func(j int) {
			time.Sleep(time.Second)
			results <- j * 2
		}(job)
	}

	for range jobs {
		log.Println("result:", <-results)
	}
}
