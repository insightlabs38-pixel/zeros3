from pathlib import Path
import re
p=Path(__file__).resolve().parent
parent=p.parent
orig=(parent/'df6566/pristine/zeros3.go').read_text()
# MA1033 selects the already computed literal count, not MA1031's interim rescan.
combined=(parent/'ma1033/clean.go.txt').read_text()
trial=(parent/'ma1031/src/zeros3.go').read_text()
def fn(s,name):
 a=re.search(r'^func (?:\([^\n]*?\) )?'+name+r'\(',s,re.M).start()
 return s[a:s.index('\n}\n',a)+3]
for name in ('dwDcoreStats','dwDcore_sampleLiterals'):
 old=fn(orig,name)
 new=fn(trial,name)
 assert combined.count(old)==1
 combined=combined.replace(old,new,1)
combined=combined.replace('full*(dwDcoreLitSplit+1+4)','full*(dwDcoreLitSplit+1+4)') # arithmetic is covered at split boundaries
(p/'src'/'zeros3.go').write_text(combined)
r=(parent/'ma1033/receipt_test.go').read_text()
r=r[:r.index('func TestMA1033GraphExact')]
r=r.replace(';"sync/atomic"','').replace('var ma1033Mode,ma1033Graph,ma1033Refines atomic.Int64','')
r=r.replace('ma1033Mode.Store(mode)','_ = mode')
r=r.replace('for _,mode:=range []int64{0,1,2,7} {','for _,mode:=range []int64{7} {')
a=r.index('func TestMA1033RefineExact')
r=r[:a]+r[a:].replace('TestMA1033RefineExact','TestMA1035RefineExact',1)
res={}
for f in ('jq-1.8.1.tar.gz','release-1.29.4.tar.gz','curl-8_17_0.tar.gz'):
 m=re.findall(r'f='+re.escape(f)+r' r=0 m=0 apply=(true|false).* hash=([a-f0-9]{64})',(parent/'ma1033/raw/matrix.log').read_text())
 assert len(m)==4 and m[:2]==m[2:]
 res[f]=[h for _,h in m[:2]]
table='\n'.join(f'"{k}":{{"{v[0]}","{v[1]}"}},' for k,v in res.items())
(p/'src'/'ma1035_test.go').write_text(r+'''func TestMA1035GraphExact(t *testing.T) {
 receipts:=map[string][2]string{
 '''+table+'''
 }
 for _,f:=range []string{"jq-1.8.1.tar.gz","release-1.29.4.tar.gz","curl-8_17_0.tar.gz"} {
  obj:=ma1033Fixtures(t,f)
  l:=newAuthLab(t)
  for i,b:=range obj {l.put(fmt.Sprintf("cohort-%02d",i),b)}
  p:=OptimizePolicy{AuthPolicy:AuthPolicy{Order:"oldest",MaxDepth:2,MaxBases:3,AllowDelta:true},Profile:"archive",Discovery:"sketch",Locality:[]int{0}}
  p.Bucket="b"
  for i:=range 2 {
   p.Apply=i==1
   var m,n runtime.MemStats;runtime.ReadMemStats(&m);start:=time.Now()
   v,e:=l.s.AuthorityOptimize(context.Background(),p);wall:=time.Since(start);runtime.ReadMemStats(&n);if e!=nil{t.Fatal(e)}
   if p.Apply&&(v.Applied<1||v.Failed!=0){t.Fatalf("expected materialized delta: %+v",v)}
   rec:=struct{Options,Encodes,Applied int; Planned,Local OptimizeState; Changes []OptimizeChange}{v.Options,v.Encodes,v.Applied,v.Planned,v.Local,v.Changes}
   b,e:=json.Marshal(rec);if e!=nil{t.Fatal(e)}
   d:=fmt.Sprintf("%x",sha256.Sum256(b))
   if d!=receipts[f][i]{t.Fatalf("%s apply=%v got %s want %s",f,p.Apply,d,receipts[f][i])}
   t.Logf("MA1035 f=%s apply=%v bytes=%d allocs=%d ns=%d hash=%s",f,p.Apply,n.TotalAlloc-m.TotalAlloc,n.Mallocs-m.Mallocs,wall.Nanoseconds(),d)
  }
  l.close();l.open();l.exact("reopened clean exact refinement")
  l.verifyOK("reopened clean exact refinement")
  read:=gf2SignedReader(t,l)
  for i,b:=range obj { got:=read(fmt.Sprintf("cohort-%02d",i),333,4096);if !bytes.Equal(got,b[333:333+4096]){t.Fatal("signed range differs")} }
  l.close()
 }
}
''')
