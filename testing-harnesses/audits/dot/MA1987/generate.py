from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type tailWriter struct'); b=s.index('func verifyRemoteObject(',a)
s=s[:a]+'''// tailWriter hashes the entire stream and retains a bounded suffix only for
// bundle trailers. pack verification uses the hash directly.
type tailWriter struct {
 h hash.Hash
 ring []byte
 pos, kept, limit int
}

func (w *tailWriter) Write(p []byte) (int,error) {
 w.h.Write(p)
 n:=len(p)
 if n==0 || w.limit==0 {return n,nil}
 if w.ring==nil {w.ring=make([]byte,w.limit)}
 if n>=len(w.ring){
  copy(w.ring,p[n-len(w.ring):])
  w.pos,w.kept=0,len(w.ring)
  return n,nil
 }
 k:=copy(w.ring[w.pos:],p)
 copy(w.ring,p[k:])
 w.pos=(w.pos+n)%len(w.ring)
 w.kept=min(w.kept+n,len(w.ring))
 return n,nil
}

// suffix returns the n retained bytes immediately before skip trailing bytes.
// The caller bounds both against kept before requesting any slice.
func (w *tailWriter) suffix(n,skip int) []byte{
 if n==0{return nil}
 end:=(w.pos+len(w.ring)-skip)%len(w.ring)
 start:=(end+len(w.ring)-n)%len(w.ring)
 if n<=len(w.ring)-start{return w.ring[start:start+n]}
 out:=make([]byte,n)
 k:=copy(out,w.ring[start:])
 copy(out[k:],w.ring)
 return out
}

'''+s[b:]
a=s.index('func verifyRemoteObject('); b=s.index('// ---- backup records',a)
v=s[a:b]
v=v.replace('''	var w *tailWriter
	err := rs.stream(ctx, key, o.entry.Size, func() io.Writer { w = &tailWriter{h: sha256.New(), max: 1 << 20}; return w })''','''	var h hash.Hash
	var w tailWriter
	err := rs.stream(ctx, key, o.entry.Size, func() io.Writer {
	  h=sha256.New()
	  if o.entry.Kind!=2 {return h}
	  w=tailWriter{h:h,limit:int(max(0,min(o.entry.Size,1<<20)))}
	  return &w
	})''',1)
v=v.replace('w.h.Sum(nil)','h.Sum(nil)',1)
x=v.index('	t := w.tail[');y=v.index('		return fmt.Errorf("remote bundle %s: trailer:',x)
v=v[:x]+'''	if w.kept<16 {
	 return fmt.Errorf("remote bundle %s has no trailer", key)
	}
	footer:=w.suffix(16,0)
	if string(footer[8:])!=remoteBundleMagic {
	 return fmt.Errorf("remote bundle %s has no trailer",key)
	}
	n:=binary.LittleEndian.Uint64(footer[:8])
	if n>uint64(w.kept-16) {
	 return fmt.Errorf("remote bundle %s: trailer exceeds the bytes read",key)
	}
	var tr remoteBundleTrailer
	if err:=json.Unmarshal(w.suffix(int(n),16),&tr);err!=nil {
'''+v[y:]
assert 'w.tail' not in v and 'limit:' in v
p.write_text(s[:a]+v+s[b:])
