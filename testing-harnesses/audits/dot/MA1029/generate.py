from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('type splBodyWindow struct {');b=s.index('func splNeedsHard',a);r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('size, base int64','size,base,demandEnd int64')
edit('const capacity = 128 << 10','''capacity:=int64(128<<10)
 if ma1029Mode.Load()&4!=0{capacity=64<<10}''')
edit('length := min(int64(capacity), r.size-off)','''length:=min(capacity,r.size-off)
 if r.demandEnd>0{length=max(n,min(length,r.demandEnd-off))}''')
edit('''	multiple := i+1 < len(t.segs) && t.segs[i+1].out < end
	window := splBodyWindow{src: d, size: t.plain}''','''
    multiple:=i+1<len(t.segs)&&t.segs[i+1].out<end
    window:=splBodyWindow{src:d,size:t.plain}
    mode:=ma1029Mode.Load()
    if multiple&&mode&3!=0{
     var eligible int
     var lastEnd int64
     for k:=i;k<len(t.segs)&&t.segs[k].out<end;k++{
      s:=&t.segs[k]
      if s.kind==splRep{continue}
      eligible++
      lastEnd=s.plain+s.plainLen
      if s.kind==splCopy{lastEnd=s.plain+min(end-s.out,s.outLen)}
     }
     if mode&1!=0&&eligible<2{multiple=false}
     if mode&2!=0{window.demandEnd=lastEnd}
    }''')
s=s[:a]+r+s[b:]
anchor='''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		return f.File.ReadAt(p, off)
	}
'''
assert s.count(anchor)==1
s=s.replace(anchor,'''func (f *packFile) ReadAt(p []byte,off int64)(int,error){
 if f.body==nil{
  n,e:=f.File.ReadAt(p,off)
  ma1029PackCalls.Add(1)
  ma1029PackBytes.Add(int64(n))
  return n,e
 }
''')
(p/'src'/'zeros3.go').write_text(s)
t=(p.parent/'ma1027/src/ma1027_test.go').read_text().replace('ma1027','ma1029').replace('MA1027','MA1029')
t=t.replace('var ma1029Mode atomic.Int64','var ma1029Mode,ma1029PackCalls,ma1029PackBytes atomic.Int64')
x='mustOK(t, l.s.authPublish(rec))'
assert t.count(x)==1
t=t.replace(x,x+'''
            _,e=l.s.finishAuthorityArchive(t.Context(),0);mustOK(t,e)
            l.close();_,packs,_:=fb13Allocation(t,l.dir);if packs==0{t.Fatal("native pack required")}
            l.open()
''')
t=t.replace('for round := range 4','for round := range 3').replace('min(512<<10, len(data)/2)','min(64<<10, len(data)/2)').replace('for i := range 8','for i := range 6').replace(')*i/8',')*i/6').replace(') * i / 8',') * i / 6').replace('base+8','base+6').replace('base + 8','base + 6')
t=t.replace('base := l.s.rep.rangeReads.Load()','''base:=l.s.rep.rangeReads.Load()
                    c0,p0:=ma1029PackCalls.Load(),ma1029PackBytes.Load()''')
t=t.replace('wall=%d children=%d','wall=%d children=%d pack_calls=%d pack_bytes=%d')
t=t.replace('wall.Nanoseconds(), st.Children)','wall.Nanoseconds(),st.Children,ma1029PackCalls.Load()-c0,ma1029PackBytes.Load()-p0)')
assert t.count('c0')==2 and t.count('p0')==2
(p/'src'/'ma1029_test.go').write_text(t)
