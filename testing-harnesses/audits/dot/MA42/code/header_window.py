"""Reuse the previous immutable pack window for consecutive entry headers."""
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
old='''	if err := repGTreadFullAt(p.src, d, off); err != nil {
		return e, err
	}
	i := int64(0)'''
new='''	// A preceding inflater may already have fetched this header. Its
	// CRC was charged only for the bytes that preceding stream consumed.
	if zr.r == p.src && zr.end == body && off >= zr.pos() && off+int64(len(d)) <= zr.next {
		k := zr.n - int(zr.next-off)
		copy(d, zr.buf[k:k+len(d)])
	} else if err := repGTreadFullAt(p.src, d, off); err != nil {
		return e, err
	}
	i := int64(0)'''
assert s.count(old)==1
Path(b).write_text(s.replace(old,new))
