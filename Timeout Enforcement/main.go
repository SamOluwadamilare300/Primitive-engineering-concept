// Timeout Enforcement

package main

import (
	"context"
	"log"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	select {
	case <-longTask():
		log.Println("task finished")
	case <-ctx.Done():
		log.Println("task timed out")
	}
}

func longTask() <-chan struct{} {
	ch := make(chan struct{})
	go func() {
		time.Sleep(5 * time.Second)
		close(ch)
	}()
	return ch
}
