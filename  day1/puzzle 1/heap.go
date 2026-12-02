package main

import "container/heap"

type MaxHeap struct {
	h    [3][2]int
	curr int
}

func (h *MaxHeap) Len() int           { return h.curr }
func (h *MaxHeap) Less(i, j int) bool { return h.h[i][1] < h.h[j][1] }
func (h *MaxHeap) Swap(i, j int)      { h.h[i], h.h[j] = h.h[j], h.h[i] }

func (h *MaxHeap) Push(x any) {
	h.h[h.curr] = x.([2]int)
	h.curr++
}

func (h *MaxHeap) Add(x [2]int) {
	if h.curr < 3 {
		heap.Push(h, x)
		return
	}

	if x[1] > h.h[0][1] {
		heap.Pop(h)
		heap.Push(h, x)
	}
}

func (h *MaxHeap) Pop() any {
	old := h.h
	n := h.curr
	x := old[n-1]
	h.curr--
	return x
}
