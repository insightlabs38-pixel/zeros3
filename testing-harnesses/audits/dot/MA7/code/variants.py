from pathlib import Path
import sys
p=Path("zeros3.go");s=p.read_text()
def edit(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)

if sys.argv[1]=='queue':
    edit('m.queue = append(m.queue[:0:0], m.queue[n:]...)',
         '''// batch owns its own copy; keep the pending queue allocation.
	m.queue = slices.Delete(m.queue, 0, n)''')
elif sys.argv[1]=='estimate':
    edit('''	n, bytes := 0, 0
	for n < len(m.queue) && n < segMaxBatchReqs {''','''	n, bytes := 0, int64(0)
	for n < len(m.queue) && n < segMaxBatchReqs {''')
    edit('''type segReq struct {
	recs []segRecord
	done chan error
	lead chan struct{}
}''','''type segReq struct {
	recs []segRecord
	bytes int64
	done chan error
	lead chan struct{}
}''')
    edit('''	r := &segReq{recs: recs, done: make(chan error, 1), lead: make(chan struct{}, 1)}
	m.mu.Lock()''','''	r := &segReq{recs: recs, done: make(chan error, 1), lead: make(chan struct{}, 1)}
	for _, rec := range recs {
		r.bytes += packRecordHeaderSize + int64(len(rec.data))
	}
	m.mu.Lock()''')
    edit('''		b := 0
		for _, rec := range m.queue[n].recs {
			b += packRecordHeaderSize + len(rec.data)
		}''','''		b := m.queue[n].bytes''')
    edit('''	for _, r := range batch {
		for _, rec := range r.recs {
			est += packRecordHeaderSize + int64(len(rec.data))
		}
	}''','''	for _, r := range batch {
		est += r.bytes
	}''')
elif sys.argv[1]=='dict':
    edit('''	const sample, per = 128, 4
	var dict []byte
	for _, r := range recs {
		if len(r) <= sample*per {
			dict = append(dict, r...)
		} else {
			for j := range per {
				o := (2*j+1)*len(r)/(2*per) - sample/2
				dict = append(dict, r[o:o+sample]...)
			}
		}
	}
	if len(dict) > packDictMaxBytes {
		dict = dict[len(dict)-packDictMaxBytes:]
	}
	if len(dict) < 1<<10 {
		return nil
	}
	return dict''','''	const sample, per = 128, 4
	// Only the suffix can survive the dictionary cap. Compute its first
	// record and the exact number of sampled bytes to skip before copying.
	start, keep := len(recs), 0
	for start > 0 && keep < packDictMaxBytes {
		start--
		keep += min(len(recs[start]), sample*per)
	}
	if keep < 1<<10 {
		return nil
	}
	skip := max(0, keep-packDictMaxBytes)
	dict := make([]byte, 0, keep-skip)
	take := func(b []byte) {
		cut := min(skip, len(b))
		skip -= cut
		dict = append(dict, b[cut:]...)
	}
	for _, r := range recs[start:] {
		if len(r) <= sample*per {
			take(r)
		} else {
			for j := range per {
				o := (2*j+1)*len(r)/(2*per) - sample/2
				take(r[o : o+sample])
			}
		}
	}
	return dict''')
elif sys.argv[1]=='buffer':
    edit('''func (m *segMgr) getBuf(n int) []byte {
	if v := m.bufs.Get(); v != nil {
		if b := *(v.(*[]byte)); cap(b) >= n {
			return b[:0]
		}
	}
	return make([]byte, 0, max(n, 64<<10))
}

func (m *segMgr) putBuf(b []byte) {
	if cap(b) <= 2*segMaxBatchBytes {
		m.bufs.Put(&b)
	}
}''','''func (m *segMgr) getBuf(n int) *[]byte {
	if p, _ := m.bufs.Get().(*[]byte); p != nil && cap(*p) >= n {
		*p = (*p)[:0]
		return p
	}
	b := make([]byte, 0, max(n, 64<<10))
	return &b
}

func (m *segMgr) putBuf(p *[]byte) {
	if cap(*p) <= 2*segMaxBatchBytes {
		m.bufs.Put(p)
	}
}''')
    edit('''	buf := m.getBuf(int(est))
	defer func() { m.putBuf(buf) }()''','''	lease := m.getBuf(int(est))
	buf := *lease
	defer func() {
		*lease = buf
		m.putBuf(lease)
	}()''')
else:
    raise SystemExit("unknown variant")
p.write_text(s)
