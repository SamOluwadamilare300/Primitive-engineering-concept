// Event Loop (Manual Reactor Pattern) 
package main

import (
	"log"
	"time"
)

func main() {
	events := make(chan string)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	go func() {
		for range ticker.C {
			events <- "tick"
		}
	}()

	for e := range events {
		log.Println("event received:", e)
	}
}
