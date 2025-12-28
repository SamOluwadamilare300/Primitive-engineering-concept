// Memory Allocation Awareness
package main

import (
	"log"
	"runtime"
)

func main() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	log.Println("heap alloc:", m.HeapAlloc)
}
