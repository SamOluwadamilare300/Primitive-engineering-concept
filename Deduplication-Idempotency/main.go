// Example of deduplication using a map to track seen IDs
package main

import "log"

func main() {
	seen := make(map[string]bool)
	ids := []string{"a", "b", "a"}

	for _, id := range ids {
		if seen[id] {
			log.Println("duplicate:", id)
			continue
		}
		seen[id] = true
		log.Println("processed:", id)
	}
}
