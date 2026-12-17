from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:3])
mode=sys.argv[3]
s=a.read_text()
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
if mode!='stock':
 s=s.replace(old,new)
if mode!='clean':
 a='func (st *packState) remoteSpanRange(loc packLoc, b *remoteBody, lo, hi int64) (int64, int64, bool) {'
 c='func (p *remotePlan) add(b *remoteBody, off, end int64) {'
 assert s.count(a)==s.count(c)==1
 s=s.replace(a,a+'\n\tma4558Span(lo > 0 || hi < int64(loc.logical))')
 s=s.replace(c,c+'\n\tma4558Range(off,end)')
 s+=''' 
var ma4558Span = func (partial bool) {}
var ma4558Range = func (lo, hi int64) {}
'''
b.write_text(s)
