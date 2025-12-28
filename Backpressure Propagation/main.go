package main

import "log"

func main() {
	ch := make(chan int)

	go func() {
		log.Println("sending")
		ch <- 1
		log.Println("sent")
	}()

	log.Println("receiving:", <-ch)
}
