// Circuit Breaker pattern example in Go

package main

import (
	"errors"
	"log"
)

func main() {
	failures := 0

	for i := 0; i < 10; i++ {
		if failures >= 3 {
			log.Println("circuit open — skipping")
			break
		}

		if err := call(); err != nil {
			failures++
			log.Println("failure", failures)
		}
	}
}

func call() error {
	return errors.New("service unavailable")
}
