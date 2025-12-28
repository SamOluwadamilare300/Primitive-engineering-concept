package main

import (
	"container/heap"
	"log"
)

type Item int
type PQ []Item

func (p PQ) Len() int            { return len(p) }
func (p PQ) Less(i, j int) bool  { return p[i] < p[j] }
func (p PQ) Swap(i, j int)       { p[i], p[j] = p[j], p[i] }
func (p *PQ) Push(x any)         { *p = append(*p, x.(Item)) }
func (p *PQ) Pop() any           { old := *p; n := len(old); x := old[n-1]; *p = old[:n-1]; return x }

func main() {
	pq := &PQ{3, 1, 2}
	heap.Init(pq)
	log.Println(heap.Pop(pq))
}
