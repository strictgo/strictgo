package adapters

import "container/heap"

type beladyEntry struct{ next int }

type beladyHeap []*beladyEntry

func (queue beladyHeap) Len() int           { return len(queue) }
func (queue beladyHeap) Less(i, j int) bool { return queue[i].next > queue[j].next }
func (queue beladyHeap) Swap(i, j int)      { queue[i], queue[j] = queue[j], queue[i] }
func (queue *beladyHeap) Push(value any)    { *queue = append(*queue, value.(*beladyEntry)) }
func (queue *beladyHeap) Pop() any          { return nil }

func beladyHitRate(next int) float64 { // want `beladyHitRate must appear before its supporting declarations \(beladyEntry, beladyHeap\)`
	var queue beladyHeap
	heap.Push(&queue, &beladyEntry{next: next})
	return float64(len(queue))
}
