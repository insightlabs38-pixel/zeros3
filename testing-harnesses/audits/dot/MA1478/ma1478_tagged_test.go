package main

import (
	"slices"
	"sync"
	"sync/atomic"
)

// An idle cached buffer retains a numeric dictionary tag, not the dictionary
// object or model. A different tag must refresh the entire prefix before use.
type ma1478TagSlot struct {
	tag    uint64
	window *[]byte
}

var ma1478Tagged struct {
	sync.Mutex
	entries []ma1478TagSlot
}

type ma1478TagPool struct {
	id           uint64
	prefix       []byte
	alloc, bytes *atomic.Int64
}

func (p *ma1478TagPool) Get() any {
	ma1478Tagged.Lock()
	i := -1
	for j := len(ma1478Tagged.entries) - 1; j >= 0; j-- {
		if ma1478Tagged.entries[j].tag == p.id {
			i = j
			break
		}
	}
	if i < 0 && len(ma1478Tagged.entries) > 0 {
		i = 0
	}
	var q ma1478TagSlot
	if i >= 0 {
		q = ma1478Tagged.entries[i]
		ma1478Tagged.entries = slices.Delete(ma1478Tagged.entries, i, i+1)
	}
	ma1478Tagged.Unlock()
	if q.window == nil {
		q.window = new([]byte)
	}
	need := len(p.prefix) + 1<<nativeBlockLog
	if cap(*q.window) < need {
		*q.window = slices.Grow((*q.window)[:0], need)
		p.alloc.Add(1)
		p.bytes.Add(int64(cap(*q.window)))
		q.tag = 0
	}
	*q.window = (*q.window)[:len(p.prefix)]
	if q.tag != p.id {
		copy(*q.window, p.prefix)
	}
	return q.window
}
func (p *ma1478TagPool) Put(x any) {
	q := ma1478TagSlot{p.id, x.(*[]byte)}
	ma1478Tagged.Lock()
	if len(ma1478Tagged.entries) == 8 {
		copy(ma1478Tagged.entries, ma1478Tagged.entries[1:])
		ma1478Tagged.entries[len(ma1478Tagged.entries)-1] = q
	} else {
		ma1478Tagged.entries = append(ma1478Tagged.entries, q)
	}
	ma1478Tagged.Unlock()
}
