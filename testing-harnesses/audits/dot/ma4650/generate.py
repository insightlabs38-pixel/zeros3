from pathlib import Path
import sys
base,out=map(Path,sys.argv[1:])
s=base.read_text()
i=s.index('func verifyRemoteObject(ctx ')
j=s.index('// ---- backup records',i)
x=s[i:j]
a='''	var w *tailWriter
	err := rs.stream(ctx, key, o.entry.Size, func() io.Writer { w = &tailWriter{h: sha256.New(), max: 1 << 20}; return w })'''
b='''	var w *tailWriter
	var h hash.Hash
	err := rs.stream(ctx, key, o.entry.Size, func() io.Writer {
		// A short/failed response must not contaminate the retry digest.
		h = sha256.New()
		if o.entry.Kind != 2 {
			return h
		}
		w = &tailWriter{h:h, max:1 << 20}
		return w
	})'''
assert x.count(a)==1 and x.count('bytes.Equal(w.h.Sum(nil), o.entry.SHA256[:])')==1
out.write_text(s[:i]+x.replace(a,b,1).replace('bytes.Equal(w.h.Sum(nil), o.entry.SHA256[:])','bytes.Equal(h.Sum(nil), o.entry.SHA256[:])',1)+s[j:])
