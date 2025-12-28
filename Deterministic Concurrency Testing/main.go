package main

import "testing"

func TestRace(t *testing.T) {
	go func() {}
}


/// run go test -race
