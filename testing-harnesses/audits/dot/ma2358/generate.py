from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='func (m *manifestReader) prefetchRemote(i int) {'
assert s.count(a)==1
s=s.replace(a,'var ma2358Mode atomic.Uint32\n\n'+a)
a='''if off, end, ok := m.pr.st.remoteSpanRange(loc, b, lo, hi); ok && (lo > 0 || hi < length) {
				m.plan.add(b, off, end)
			} else {
				m.plan.add(b, int64(loc.off)-m.pr.st.packs[loc.pack].recHdr(), int64(loc.off)+int64(loc.stored))
			}'''
b='''// Whole-record planning always used the header+payload branch.
            // A verified read index only affects genuinely partial records.
            if (lo > 0 || hi < length) || ma2358Mode.Load()!=1 {
                if off,end,ok:=m.pr.st.remoteSpanRange(loc,b,lo,hi); ok&&(lo>0||hi<length) {
                    m.plan.add(b,off,end)
                    continue
                }
            }
			m.plan.add(b, int64(loc.off)-m.pr.st.packs[loc.pack].recHdr(), int64(loc.off)+int64(loc.stored))'''
assert s.count(a)==1
p.write_text(s.replace(a,b))
