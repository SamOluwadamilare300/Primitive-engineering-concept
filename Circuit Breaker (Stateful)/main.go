// Circuit Breaker 
package main

import (
	"errors"
	"log"
)

func main() {
	failures := 0
	open := false

	for i := 0; i < 5; i++ {
		if open {
			log.Println("circuit open")
			return
		}

		if err := call(); err != nil {
			failures++
			if failures >= 3 {
				open = true
			}
		}
	}
}

func call() error {
	return errors.New("failure")
}
