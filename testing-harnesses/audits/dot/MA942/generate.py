from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma939/source/zeros3.go').read_text()
a=s.index('type repGTzreader struct {')
b=s.index('// InflateTo streams',a)
r=s[a:b]
old='inflater io.ReadCloser // only refers to this zreader, which clears its source on release'
if old not in r:
 x=[l for l in r.splitlines() if 'inflater' in l and 'io.ReadCloser' in l]
 assert len(x)==1,x
 old=x[0].strip()
assert r.count(old)==1
r=r.replace(old,old+'\n copyScratch []byte')
old='n, err := io.Copy(io.MultiWriter(sink, w), io.LimitReader(fr, want+1))'
assert r.count(old)==1
r=r.replace(old,'''mode:=ma942Mode.Load()
 var dst io.Writer
 if mode&2!=0&&w==io.Discard{dst=sink}else{dst=io.MultiWriter(sink,w)}
 limited:=io.LimitReader(fr,want+1)
 var n int64
 var err error
 if mode&1!=0 {
  size:=int(min(want+1,32<<10))
  if cap(z.copyScratch)<size{z.copyScratch=make([]byte,size)}
  n,err=io.CopyBuffer(dst,limited,z.copyScratch[:size])
 }else{n,err=io.Copy(dst,limited)}''')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
