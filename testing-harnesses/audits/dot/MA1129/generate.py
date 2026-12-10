from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
s=(r/'ma1128/src/zeros3.go').read_text().replace('ma1128','ma1129')
a=s.index('func (c *repReadCache) putRoot(')
b=s.index('\n}',a)+2
q=s[a:b]
o='cost := 6*fileSize + 512'
assert q.count(o)==1
q=q.replace(o,'''cost := 6*fileSize + 512
 if ma1129Mode.Load()&4!=0 && len(r.Descs)==1 && fileSize>=4096{
   for _,d:=range r.Descs{
     if len(d.Refs)>=128&&len(d.Refs)<=1024&&len(d.offs)==len(d.Refs)+1{
       // Charge owned capacities, allow 1 KiB for the root/map/queue
       // plus an allocator margin, and keep other shapes on stock pricing.
       nominal:=1024+int64(len(r.ManifestUUID))+repMA1129DescSize+
          int64(cap(d.Refs))*repMA1129RefSize+int64(cap(d.offs))*8
       cost=nominal+max(int64(2048),nominal/4)
     }
   }
 }''',1)
s=s[:a]+'''var repMA1129DescSize=int64(reflect.TypeOf(repDesc{}).Size())
var repMA1129RefSize=int64(reflect.TypeOf(repChunkRef{}).Size())
'''+q+s[b:]
(p/'src/zeros3.go').write_text(s)
m=(r/'ma1128/receipt_test.go').read_text().replace('ma1128','ma1129').replace('MA1128','MA1129')
m=m.replace('[]int{0,8,16}','[]int{8,12,16}')
m=m.replace('[][]int64{{0,1,2,3,0},{3,2,0,1,0},{0,3,1,2,0}}','[][]int64{{3,7,3},{7,3,7},{3,7,3},{7,3,7}}')
m=m.replace('t.Logf("aux=', 'runtime.GC();var post runtime.MemStats;runtime.ReadMemStats(&post)\n    t.Logf("aux=')
m=m.replace('wall=%d alloc=%d",', 'wall=%d alloc=%d live_pre=%d live_post=%d",')
m=m.replace('wrappers,tot,co,ns,b.TotalAlloc-a.TotalAlloc)', 'wrappers,tot,co,ns,b.TotalAlloc-a.TotalAlloc,a.HeapAlloc,post.HeapAlloc)')

(p/'src/ma1129_test.go').write_text(m)
