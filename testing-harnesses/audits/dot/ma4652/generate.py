from pathlib import Path
import sys
base,out,variant,ring=map(Path,sys.argv[1:])
s=base.read_text()
i=s.index('func verifyRemoteObject(ctx ')
j=s.index('// ---- backup records',i)
v=variant.read_text()
v=v[v.index('func verifyRemoteObjectRing4612'):]
v=v.replace('verifyRemoteObjectRing4612','verifyRemoteObject',1).replace('tailRing4612','remoteBundleTail')
a='''	var w *remoteBundleTail
	err := rs.stream(ctx, key, o.entry.Size, func() io.Writer {
		w = &remoteBundleTail{h:sha256.New(),b:make([]byte,min(max(o.entry.Size,0),1<<20))}
		return w
	})'''
b='''	var w *remoteBundleTail
	var h hash.Hash
	err := rs.stream(ctx, key, o.entry.Size, func() io.Writer {
		h = sha256.New()
		if o.entry.Kind != 2 {
			// Keep the legacy individual proof path in this bundle-only change.
			return &tailWriter{h:h, max:1<<20}
		}
		w = &remoteBundleTail{h:h,b:make([]byte,min(max(o.entry.Size,0),1<<20))}
		return w
	})'''
assert v.count(a)==1 and v.count('bytes.Equal(w.h.Sum(nil), o.entry.SHA256[:])')==1
v=v.replace(a,b).replace('bytes.Equal(w.h.Sum(nil), o.entry.SHA256[:])','bytes.Equal(h.Sum(nil), o.entry.SHA256[:])')
r=ring.read_text()
r=r[r.index('type tailRing4612'):r.index('func TestMA4612TailRingExact')].replace('tailRing4612','remoteBundleTail')
out.write_text(s[:i]+r+v+'\n'+s[j:])
