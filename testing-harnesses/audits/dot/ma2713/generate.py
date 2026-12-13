from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) runWhole(');b=s.index('\n}\n',a)+3
v=s[a:b]
Path(sys.argv[3]).write_text('package main\n\nimport("crypto/sha256";"encoding/hex";"fmt";"hash";"math";"slices";"sync")\n\n'+v.replace('func (s *Store) runWhole(', 'func (s *Store) ma2713StockRunWhole('))
def edit(old,new):
 global v
 assert v.count(old)==1, old
 v=v.replace(old,new)
edit('''	data := make([][]byte, len(p.reads))
	errs := make([]error, len(p.reads))
	left := slices.Clone(p.uses)''','''	// With no shared read, each entry is consumed exactly once in order.
	// A serial caller needs no table; a parallel reader only needs slots
	// for the bounded claimed-but-not-consumed window.
	noReuse := len(p.reads) == len(p.seqR)
	var data [][]byte
	var errs []error
	var left []int32
	if !noReuse {
		data = make([][]byte, len(p.reads))
		errs = make([]error, len(p.reads))
		left = slices.Clone(p.uses)
	}''')
edit('''		defer h.close()
		next := int32(0)''','''		defer h.close()
		if noReuse {
			for r, j := range p.seqM {
				pre.at(tbl, p, r)
				fire(r)
				d, err := s.casReadH(tbl.keys[p.reads[r]], nil, h)
				feed(int(j), d, err)
			}
			return
		}
		next := int32(0)''')
edit('''	ready := make([]bool, len(p.reads))
	var claimed, consumed int
	stop := false
	window := 2 * workers''','''	var claimed, consumed int
	stop := false
	window := 2 * workers
	type readSlot struct {
		data []byte
		err error
		ready bool
	}
	var ring []readSlot
	var ready []bool
	if noReuse {
		ring = make([]readSlot, min(window, len(p.reads)))
	} else {
		ready = make([]bool, len(p.reads))
	}''')
edit('''				data[r], errs[r], ready[r] = d, err, true
				cond.Broadcast()''','''				if noReuse {
					ring[r%len(ring)] = readSlot{d, err, true}
				} else {
					data[r], errs[r], ready[r] = d, err, true
				}
				cond.Broadcast()''')
edit('''	next := int32(0)
	for q, j := range p.seqM {''','''	if noReuse {
		for r, j := range p.seqM {
			pre.at(tbl, p, r)
			mu.Lock()
			slot := &ring[r%len(ring)]
			for !slot.ready {
				cond.Wait()
			}
			d, err := slot.data, slot.err
			*slot = readSlot{}
			consumed = r + 1
			cond.Broadcast()
			mu.Unlock()
			chans[int(j)%workers] <- job{int32(j), d, err}
		}
	} else {
	next := int32(0)
	for q, j := range p.seqM {''')
edit('''	for _, c := range chans {
		close(c)''','''	}
	for _, c := range chans {
		close(c)''')
Path(sys.argv[2]).write_text(s[:a]+v+s[b:])
