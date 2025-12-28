// Bulkhead Isolation
package main

import "log"

func main() {
	payments := make(chan int, 1)
	emails := make(chan int, 5)

	payments <- 1
	emails <- 1

	log.Println("systems isolated")
}
