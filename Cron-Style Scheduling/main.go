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

	// Handle SIGINT / SIGTERM
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)

	go func() {
		<-sig
		log.Println("received shutdown signal")
		cancel()
	}()

	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	log.Println("cron scheduler started")

	for {
		select {
		case <-ticker.C:
			go runJob(ctx)
		case <-ctx.Done():
			log.Println("scheduler stopped")
			return
		}
	}
}

func runJob(ctx context.Context) {
	log.Println("job started")

	select {
	case <-time.After(2 * time.Second):
		log.Println("job completed")
	case <-ctx.Done():
		log.Println("job cancelled")
	}
}
