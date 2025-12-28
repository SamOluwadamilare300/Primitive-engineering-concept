// load shedding using a buffered channel in Go
package main

import (
	"log"
)

func main() {
	queue := make(chan int, 2)

	for i := 1; i <= 5; i++ {
		select {
		case queue <- i:
			log.Println("accepted job", i)
		default:
			log.Println("rejected job", i)
		}
	}
}
