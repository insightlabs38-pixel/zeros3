from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (st *packState) remoteSpanRange(')
s=s[:a]+'''var ma1551Skip, ma1551Fold bool
var ma1551Observe func(*remoteBody, [][2]int64)
var ma1551Lookups int

'''+s[a:]
a=s.index('func (st *packState) remoteSpanRange(')
a=s.index('\n',a)
s=s[:a]+'''
	if ma1551Observe != nil { ma1551Lookups++ }'''+s[a:]
x='p.ranges[b] = append(p.ranges[b], [2]int64{b.side.Offset + off, b.side.Offset + end})'
assert s.count(x)==1
s=s.replace(x,'''lo, hi := b.side.Offset+off, b.side.Offset+end
	rs := p.ranges[b]
	if ma1551Fold && len(rs) != 0 {
		last := &rs[len(rs)-1]
		if lo <= last[1] && hi >= last[0] {
			last[0], last[1] = min(last[0],lo),max(last[1],hi)
			return
		}
	}
	p.ranges[b] = append(rs, [2]int64{lo,hi})''')
x='''		if st, err := remoteStoreFor(b.root); err == nil {
			st.noteObject(b.side)
			st.prefetch(b.side.Key, b.side.ObjectSize, rs)
		}'''
assert s.count(x)==1
s=s.replace(x,'''		if ma1551Observe != nil {
			ma1551Observe(b,rs)
		} else if st, err := remoteStoreFor(b.root); err == nil {
			st.noteObject(b.side)
			st.prefetch(b.side.Key, b.side.ObjectSize, rs)
		}''')
x='''			if off, end, ok := m.pr.st.remoteSpanRange(loc, b, lo, hi); ok && (lo > 0 || hi < length) {
				m.plan.add(b, off, end)
			} else {'''
y='''			var off, end int64
			var ok bool
			partial := lo > 0 || hi < length
			if !ma1551Skip || partial {
				off, end, ok = m.pr.st.remoteSpanRange(loc, b, lo, hi)
			}
			if ok && partial {
				m.plan.add(b, off, end)
			} else {'''
assert s.count(x)==1
p.write_text(s.replace(x,y))
