from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (k *repDXwalker) fixed(');z=s.index('\n// Port source',a)
f=s[a:z]
needle='''	var v uint32
	if enc == repDXEncU16 {
		v = repDXle16(k.data.span(off, 2))
	} else {
		v = repDXle32(k.data.span(off, 4))
	}'''
assert f.count(needle)==1
f=f.replace(needle,'''	width := int64(4)
	if enc == repDXEncU16 { width=2 }
	p := off-k.data.lo
	var raw []byte
	if off>=0 && off<=k.data.size-width && p>=0 && p<=int64(len(k.data.buf))-width {
		raw=k.data.buf[p:p+width]
	} else {
		raw=k.data.span(off,width)
	}
	var v uint32
	if enc==repDXEncU16 {v=repDXle16(raw)} else {v=repDXle32(raw)}''')
s=s[:a]+f+s[z:]
Path(dst).write_text(s)
