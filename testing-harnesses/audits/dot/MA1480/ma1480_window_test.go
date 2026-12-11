package main

import (
	"slices"
	"sync/atomic"
)

// Per-dictionary prefix-preserving slots plus bounded process-wide spill.
// Spill windows always receive the new verified prefix before use.
var ma1480Spill = make(chan *[]byte, 8)

type ma1480Window struct {
	prefix       []byte
	own          chan *[]byte
	alloc, bytes *atomic.Int64
}

func (w *ma1480Window) Get() any {
	select {
	case q := <-w.own:
		return q
	default:
	}
	var q *[]byte
	select {
	case q = <-ma1480Spill:
	default:
		q = new([]byte)
	}
	need := len(w.prefix) + 1<<nativeBlockLog
	if cap(*q) < need {
		*q = slices.Grow((*q)[:0], need)
		w.alloc.Add(1)
		w.bytes.Add(int64(cap(*q)))
	}
	*q = (*q)[:len(w.prefix)]
	copy(*q, w.prefix)
	return q
}
func (w *ma1480Window) Put(x any) {
	p := x.(*[]byte)
	select {
	case w.own <- p:
		return
	default:
	}
	select {
	case ma1480Spill <- p:
	default:
	}
}
