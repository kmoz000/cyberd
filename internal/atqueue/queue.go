// Package atqueue provides lock-free AT command queue
package atqueue

import (
	"sync/atomic"
)

// Priority levels
type Priority uint8

const (
	PrioBackground Priority = iota
	PrioNormal
	PrioHigh
	PrioUrgent
)

const (
	QueueSize  = 64
	QueueMask  = QueueSize - 1
)

// Request is an AT command request
type Request struct {
	ID      uint32
	Command string
	Prio    Priority
	Timeout int // milliseconds
	RespCh  chan *Response
}

// Response is an AT command response
type Response struct {
	Data  string
	Error string
}

// Queue is a lock-free ring buffer
type Queue struct {
	buf  [QueueSize]*Request
	head atomic.Uint32
	tail atomic.Uint32
}

// NewQueue creates a new queue
func NewQueue() *Queue {
	return &Queue{}
}

// Enqueue adds request to queue
func (q *Queue) Enqueue(req *Request) bool {
	head := q.head.Load()
	tail := q.tail.Load()

	if ((head + 1) & QueueMask) == (tail & QueueMask) {
		return false // full
	}

	q.buf[head&QueueMask] = req
	q.head.Add(1)
	return true
}

// Dequeue removes request from queue
func (q *Queue) Dequeue() *Request {
	tail := q.tail.Load()
	head := q.head.Load()

	if (tail & QueueMask) == (head & QueueMask) {
		return nil // empty
	}

	req := q.buf[tail&QueueMask]
	q.tail.Add(1)
	return req
}

// DequeuePriority finds highest priority entry
func (q *Queue) DequeuePriority() *Request {
	tail := q.tail.Load()
	head := q.head.Load()

	if (tail & QueueMask) == (head & QueueMask) {
		return nil
	}

	// Find highest priority
	bestIdx := tail
	bestPrio := q.buf[tail&QueueMask].Prio

	for i := tail; i != head; i++ {
		idx := i & QueueMask
		if q.buf[idx].Prio > bestPrio {
			bestPrio = q.buf[idx].Prio
			bestIdx = i
			if bestPrio == PrioUrgent {
				break
			}
		}
	}

	// Swap with tail if not already there
	if bestIdx != tail {
		q.buf[tail&QueueMask], q.buf[bestIdx&QueueMask] =
			q.buf[bestIdx&QueueMask], q.buf[tail&QueueMask]
	}

	req := q.buf[tail&QueueMask]
	q.tail.Add(1)
	return req
}

// IsEmpty returns true if queue is empty
func (q *Queue) IsEmpty() bool {
	return q.head.Load() == q.tail.Load()
}

// Count returns number of items in queue
func (q *Queue) Count() uint32 {
	return (q.head.Load() - q.tail.Load()) & QueueMask
}

// ID generator
var idCounter atomic.Uint32

// NextID returns next request ID
func NextID() uint32 {
	return idCounter.Add(1)
}
