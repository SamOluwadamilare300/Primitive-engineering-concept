// Context Propagation Across Layers
package main

import (
	"context"
	"log"
)

func main() {
	ctx := context.WithValue(context.Background(), "requestID", "abc-123")
	process(ctx)
}

func process(ctx context.Context) {
	log.Println("requestID:", ctx.Value("requestID"))
}
