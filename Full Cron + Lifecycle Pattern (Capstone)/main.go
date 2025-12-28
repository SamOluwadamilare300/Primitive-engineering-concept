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
		cancel()
	}()

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			go job(ctx)
		case <-ctx.Done():
			log.Println("shutdown complete")
			return
		}
	}
}

func job(ctx context.Context) {
	select {
	case <-time.After(5 * time.Second):
		log.Println("job done")
	case <-ctx.Done():
		log.Println("job cancelled")
	}
}
