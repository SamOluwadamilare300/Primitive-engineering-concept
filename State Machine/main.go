// State Machine
package main

import "log"

type State int

const (
	Idle State = iota
	Running
	Stopped
)

func main() {
	state := Idle

	switch state {
	case Idle:
		log.Println("idle → running")
		state = Running
	case Running:
		log.Println("running")
	}
}
