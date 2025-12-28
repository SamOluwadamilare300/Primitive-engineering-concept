package main

import (
	"encoding/json"
	"log"
	"os"
)

func main() {
	state := map[string]int{"counter": 10}
	data, _ := json.Marshal(state)

	os.WriteFile("state.json", data, 0644)
	log.Println("state saved")
}
