package main

import (
	"log"
	"sync/atomic"
)

func main() {
	var count int64
	atomic.AddInt64(&count, 1)
	log.Println("count:", count)
}
