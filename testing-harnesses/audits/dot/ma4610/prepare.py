from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func verifyRemoteObject(ctx')
j=s.index('\n// ---- backup records',i)
f=s[i:j]
f=f[:f.rindex('\n}')+2]
f=f.replace('func verifyRemoteObject(', 'func verifyRemoteObjectNoPackTail4610(',1)
old='err := rs.stream(ctx, key, o.entry.Size, func() io.Writer { w = &tailWriter{h: sha256.New(), max: 1 << 20}; return w })'
new='''err := rs.stream(ctx, key, o.entry.Size, func() io.Writer {
		w = &tailWriter{h:sha256.New(),max:1<<20}
		if o.entry.Kind != 2 {
			return w.h
		}
		return w
	})'''
assert f.count(old)==1
b.write_text('package main\nimport ("context";"fmt";"io";"crypto/sha256";"bytes";"encoding/binary";"encoding/json";"slices")\n'+f.replace(old,new))
