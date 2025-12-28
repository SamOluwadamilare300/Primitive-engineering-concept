package main

import (
	"errors"
	"log"
	"time"
)

func main() {
	delay := time.Second
	maxRetries := 5

	for attempt := 1; attempt <= maxRetries; attempt++ {
		err := unreliableOperation()
		if err == nil {
			log.Println("operation succeeded")
			return
		}

		log.Printf("attempt %d failed: %v\n", attempt, err)
		time.Sleep(delay)
		delay *= 2
	}

	log.Println("all retries exhausted")
}

func unreliableOperation() error {
	return errors.New("temporary failure")
}
