#!/usr/bin/env python3
"""Generate the MA138 resident-extra credit candidate; includes nil baseline switch."""
from pathlib import Path
from argparse import ArgumentParser

p=ArgumentParser()
p.add_argument("source",type=Path)
p.add_argument("out",type=Path)
a=p.parse_args()
s=a.source.read_text()

def replace(old,new):
    global s
    if s.count(old)!=1:
        raise ValueError((s.count(old), old))
    s=s.replace(old,new,1)

replace("borrowed       int // producer-owned buffers acquired for this writer",
"""borrowed       int // producer-owned buffers acquired for this writer
	extraCredits   chan struct{} // shared extra buffers this writer may acquire
	resident       *packResidentCredits""")
replace('type packWBuf struct {\n','type packWBuf struct {\n\tshared bool // held against both the writer and its shared domain\n')
replace('var packWBufPool = sync.Pool',
'''// packResidentCredits bounds actively owned buffers in excess of one
// private progress buffer per active writer. Pool/GC retention is separate.
type packResidentCredits struct {
	slots chan struct{}
}

func newPackResidentCredits(n int) *packResidentCredits {
	r := &packResidentCredits{slots: make(chan struct{}, n)}
	for range n {
		r.slots <- struct{}{}
	}
	return r
}

var packWriteResidents = newPackResidentCredits(16)

var packWBufPool = sync.Pool''')
replace('w.cur = packWBufPool.Get().(*packWBuf)\n\treturn w','w.cur = packWBufPool.Get().(*packWBuf)\n\tw.resident = packWriteResidents\n\treturn w')
replace('w.free = make(chan *packWBuf, packWriteBufs)',
'''if w.resident == nil {
		w.free = make(chan *packWBuf, packWriteBufs)
	} else {
		w.free = make(chan *packWBuf, 1) // private buffer never needs shared credit
		w.extraCredits = make(chan struct{}, packWriteBufs-1)
		for range cap(w.extraCredits) {
			w.extraCredits <- struct{}{}
		}
	}''')
replace('b.n = 0\n\t\tw.free <- b\n\t\tw.pend.Done()',
'''b.n = 0
		if b.shared {
			w.returnExtra(b)
		} else {
			w.free <- b
		}
		w.pend.Done()''')
replace('func (w *packWriter) takeBuffer() *packWBuf {\n',
'''func (w *packWriter) returnExtra(b *packWBuf) {
	b.shared = false
	packWBufPool.Put(b)
	w.resident.slots <- struct{}{}
	w.extraCredits <- struct{}{}
}

// Borrow only if the private buffer isn't already available. Waiting on
// either always permits independent progress through the writer's own slot.
func (w *packWriter) takeResidentBuffer() *packWBuf {
	select {
	case b := <-w.free:
		return b
	default:
	}
	select {
	case b := <-w.free:
		return b
	case <-w.extraCredits:
	}
	select {
	case b := <-w.free:
		w.extraCredits <- struct{}{}
		return b
	case <-w.resident.slots:
		b := packWBufPool.Get().(*packWBuf)
		b.shared = true
		return b
	}
}

func (w *packWriter) takeBuffer() *packWBuf {
	if w.resident != nil {
		return w.takeResidentBuffer()
	}
''')
replace('w.cur.n = 0\n\tpackWBufPool.Put(w.cur)',
'''w.cur.n = 0
	if w.cur.shared {
		w.returnExtra(w.cur)
	} else {
		packWBufPool.Put(w.cur)
	}''')
a.out.write_text(s)
