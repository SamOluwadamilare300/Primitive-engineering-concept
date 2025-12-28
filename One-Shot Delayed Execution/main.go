package main

import (
	"log"
	"time"
)

func main() {
	log.Println("waiting 10 seconds before execution")

	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()

	<-timer.C
	runJob()
}

func runJob() {
	log.Println("delayed job executed")
}
