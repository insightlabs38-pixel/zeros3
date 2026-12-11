package main

import (
	"slices"
	"sync"
	"sync/atomic"
)

// An idle cached buffer retains a numeric dictionary tag, not the dictionary
// object or model. A different tag must refresh the entire prefix before use.
type ma1480TagSlot struct {
	tag    uint64
	window *[]byte
}

var ma1480Tagged struct {
	sync.Mutex
	entries []ma1480TagSlot
}

type ma1480TagPool struct {
	id           uint64
	prefix       []byte
	alloc, bytes *atomic.Int64
	hits, copies *atomic.Int64
}

func (p *ma1480TagPool) Get() any {
	ma1480Tagged.Lock()
	i := -1
	for j := len(ma1480Tagged.entries) - 1; j >= 0; j-- {
		if ma1480Tagged.entries[j].tag == p.id {
			i = j
			break
		}
	}
	if i < 0 && len(ma1480Tagged.entries) > 0 {
		i = 0
	}
	var q ma1480TagSlot
	if i >= 0 {
		q = ma1480Tagged.entries[i]
		ma1480Tagged.entries = slices.Delete(ma1480Tagged.entries, i, i+1)
	}
	ma1480Tagged.Unlock()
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
		p.copies.Add(1)
	} else {
		p.hits.Add(1)
	}
	return q.window
}
func (p *ma1480TagPool) Put(x any) {
	q := ma1480TagSlot{p.id, x.(*[]byte)}
	ma1480Tagged.Lock()
	if len(ma1480Tagged.entries) == 8 {
		copy(ma1480Tagged.entries, ma1480Tagged.entries[1:])
		ma1480Tagged.entries[len(ma1480Tagged.entries)-1] = q
	} else {
		ma1480Tagged.entries = append(ma1480Tagged.entries, q)
	}
	ma1480Tagged.Unlock()
}
