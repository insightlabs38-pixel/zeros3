from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
a=s.index('func (r *remoteStore) prefetch(')
b=s.index('// ---- persistent page cache',a)
f=s[a:b]
old='func (r *remoteStore) prefetch(key string, size int64, ranges [][2]int64) {'
assert f.count(old)==1 and f.count('gap := r.gapBytes()')==1
f=f.replace(old,old+'''
 r.ma1202PrefetchGap(key,size,ranges,r.gapBytes())
}
func (r *remoteStore) ma1202PrefetchGap(key string, size int64, ranges [][2]int64,gap int64) {''',1).replace('gap := r.gapBytes()','',1)
s=s[:a]+f+s[b:]
a='func (p *remotePlan) flush() {'
assert s.count(a)==1
s=s.replace(a,a+'\n if mode:=ma1202Mode.Load();mode!=0&&len(p.ranges)>1&&ma1202Flush(p.ranges,mode){return}',1)
p.write_text(s)
