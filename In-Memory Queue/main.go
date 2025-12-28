// In-Memory Queue
package main

import (
	"log"
)

func main() {
	queue := make(chan int, 3)

	queue <- 1
	queue <- 2
	queue <- 3

	close(queue)

	for job := range queue {
		log.Println("processing job", job)
	}
}
