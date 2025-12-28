// Event Watchers and Subscriptions 
package main

import "log"

func main() {
	events := make(chan string)

	go func() {
		events <- "config updated"
	}()

	log.Println(<-events)
}
