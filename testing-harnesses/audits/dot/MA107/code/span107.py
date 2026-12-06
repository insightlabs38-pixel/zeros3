from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
needle='func (s *repDXwalkSource) span(off, n int64) []byte {'
assert s.count(needle)==1
s=s.replace(needle,'''// Keep already-resident source spans independent of cold refill work.
func (s *repDXwalkSource) span(off,n int64) []byte {
	if n>0 && n<=2<<20 && off>=0 && off<=s.size && n<=s.size-off {
		p:=off-s.lo
		if p>=0 && p<=int64(len(s.buf))-n {return s.buf[p:p+n]}
	}
	return s.repDXslowSpan(off,n)
}
func (s *repDXwalkSource) repDXslowSpan(off, n int64) []byte {''',1)
Path(dst).write_text(s)
