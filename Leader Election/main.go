// Ownership (Leader Election) Example in Go

package main

import "log"

func main() {
	lock := make(chan struct{}, 1)

	lock <- struct{}{}
	select {
	case <-lock:
		log.Println("I am the leader")
	default:
		log.Println("not leader")
	}
}
