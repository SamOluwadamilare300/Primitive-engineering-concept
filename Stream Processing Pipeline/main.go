package main

import "log"

func main() {
	in := make(chan int)
	out := make(chan int)

	go func() {
		for v := range in {
			out <- v * 2
		}
	}()

	go func() {
		in <- 2
		close(in)
	}()

	log.Println(<-out)
}
