

package main

import (
	"log"
	"time"
)

func main() {
	limiter := time.NewTicker(1 * time.Second)
	defer limiter.Stop()

	for i := 1; i <= 5; i++ {
		<-limiter.C
		log.Println("request processed", i)
	}
}
