package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)

	go func() {
		<-sig
		log.Println("shutdown signal received")
		cancel()
	}()

	log.Println("service started")

	select {
	case <-time.After(30 * time.Second):
		log.Println("work completed")
	case <-ctx.Done():
		log.Println("graceful shutdown")
	}
}
