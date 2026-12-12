from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
old='''			if off, end, ok := m.pr.st.remoteSpanRange(loc, b, lo, hi); ok && (lo > 0 || hi < length) {
				m.plan.add(b, off, end)
			} else {
				m.plan.add(b, int64(loc.off)-m.pr.st.packs[loc.pack].recHdr(), int64(loc.off)+int64(loc.stored))
			}'''
new='''			if lo > 0 || hi < length {
				if off, end, ok := m.pr.st.remoteSpanRange(loc, b, lo, hi); ok {
					m.plan.add(b, off, end)
					continue
				}
			}
			m.plan.add(b, int64(loc.off)-m.pr.st.packs[loc.pack].recHdr(), int64(loc.off)+int64(loc.stored))'''
assert s.count(old)==1
p.write_text(s.replace(old,new))
