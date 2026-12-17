from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func verifyRemoteObject(ctx')
j=s.index('\n// ---- backup records',i)
f=s[i:j].replace('func verifyRemoteObject(', 'func verifyRemoteObjectRing4612(',1)
old='''	var w *tailWriter
	err := rs.stream(ctx, key, o.entry.Size, func() io.Writer { w = &tailWriter{h: sha256.New(), max: 1 << 20}; return w })'''
new='''	var w *tailRing4612
	err := rs.stream(ctx, key, o.entry.Size, func() io.Writer {
		w = &tailRing4612{h:sha256.New(),b:make([]byte,min(max(o.entry.Size,0),1<<20))}
		return w
	})'''
assert f.count(old)==1
f=f.replace(old,new)
a0=f.index('\tt := w.tail')
b0=f.index('\tfor _, m := range o.members',a0)
f=f[:a0]+'''	footer:=w.end(16)
	if len(footer)!=16 || string(footer[8:]) != remoteBundleMagic {
		return fmt.Errorf("remote bundle %s has no trailer", key)
	}
	n := binary.LittleEndian.Uint64(footer[:8])
	if n > uint64(w.n-16) {
		return fmt.Errorf("remote bundle %s: trailer exceeds the bytes read", key)
	}
	t := w.end(int(n)+16)
	var tr remoteBundleTrailer
	if err := json.Unmarshal(t[:int(n)], &tr); err != nil {
		return fmt.Errorf("remote bundle %s: trailer: %w", key, err)
	}
'''+f[b0:]
b.write_text('package main\nimport ("context";"fmt";"io";"crypto/sha256";"bytes";"encoding/binary";"encoding/json";"slices")\n'+f)
