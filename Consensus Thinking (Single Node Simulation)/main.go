
//  Single node simulation

package main

import "log"

func main() {
	term := 1
	leader := true

	if leader {
		log.Println("leader elected for term", term)
	}
}
