from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
x='p.ranges[b] = append(p.ranges[b], [2]int64{b.side.Offset + off, b.side.Offset + end})'
assert s.count(x)==1
s=s.replace(x,'''lo, hi := b.side.Offset+off, b.side.Offset+end
	rs := p.ranges[b]
	// Only fold touching or overlapping intervals; gap policy and
	// prefetch admission still run at flush time.
	if len(rs) != 0 {
		last := &rs[len(rs)-1]
		if lo <= last[1] && hi >= last[0] {
			last[0], last[1] = min(last[0],lo),max(last[1],hi)
			return
		}
	}
	p.ranges[b] = append(rs, [2]int64{lo,hi})''')
x='''			if off, end, ok := m.pr.st.remoteSpanRange(loc, b, lo, hi); ok && (lo > 0 || hi < length) {
				m.plan.add(b, off, end)
			} else {
				m.plan.add(b, int64(loc.off)-m.pr.st.packs[loc.pack].recHdr(), int64(loc.off)+int64(loc.stored))
			}'''
assert s.count(x)==1
s=s.replace(x,'''			if lo > 0 || hi < length {
				if off, end, ok := m.pr.st.remoteSpanRange(loc, b, lo, hi); ok {
					m.plan.add(b, off, end)
					continue
				}
			}
			m.plan.add(b, int64(loc.off)-m.pr.st.packs[loc.pack].recHdr(), int64(loc.off)+int64(loc.stored))''')
p.write_text(s)
