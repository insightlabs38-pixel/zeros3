from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
r=(p.parent/'ma1038/replacement.txt').read_text().replace(' const chunk=1<<20',' chunk:=int64(1<<20)\n if ma1045Mode.Load()&1!=0 {chunk=256<<10}\n ma1045Builds.Add(1)',1)
r=r.replace('chunk+p.Window-1','chunk+int64(p.Window)-1')
r=r.replace('x.BuildReads+=a.read','x.BuildReads+=a.read\n  ma1045LogicalCalls.Add(1)\n  ma1045LogicalBytes.Add(a.read)',1)
a=s.index('// BuildWIndex indexes base with');b=s.index('func dwDcore_readFull',a)
s=s[:a]+r+'\n'+s[b:]
a=s.index('func dwDcoreWEncode(');b=s.index('// writeTable',a);q=s[a:b]
o='''	inflight := wp.Workers * 2
	jobs := make(chan *job, inflight)'''
assert q.count(o)==1
q=q.replace(o,'''	inflight := wp.Workers * 2
 ma1045Encodes.Add(1)
 if ma1045Mode.Load()&2!=0 {inflight=wp.Workers}
	jobs := make(chan *job, inflight)''',1)
s=s[:a]+q+s[b:]
o='''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		return f.File.ReadAt(p, off)
	}'''
assert s.count(o)==1
s=s.replace(o,'''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
 if f.body == nil {
  n,e:=f.File.ReadAt(p,off)
  ma1045PackCalls.Add(1);ma1045PackBytes.Add(int64(n))
  return n,e
 }''',1)
(p/'src'/'zeros3.go').write_text(s)
