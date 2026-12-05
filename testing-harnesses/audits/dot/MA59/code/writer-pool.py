"""Isolate plan-cache metadata writer reuse without changing the wire format."""
import sys
from pathlib import Path
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
a,b=s.index('// put writes an entry without fsync:'),s.index('func (c *rgPlanCache) path')
if b<a:
    b=s.index('\n}\n',a)+3
q=s[a:b]
q="""// Reset to io.Discard before returning a writer so no plan buffer remains live.
var rgPlanDeflate = sync.Pool{New: func() any {
	w, _ := flate.NewWriter(io.Discard, flate.BestSpeed)
	return w
}}

"""+q
old="""	zw, _ := flate.NewWriter(&z, flate.BestSpeed)
	zw.Write(raw)
	zw.Close()"""
assert q.count(old)==1
q=q.replace(old,"""	zw := rgPlanDeflate.Get().(*flate.Writer)
	zw.Reset(&z)
	zw.Write(raw)
	zw.Close()
	zw.Reset(io.Discard)
	rgPlanDeflate.Put(zw)""")
dst.write_text(s[:a]+q+s[b:])
