from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent/'lr428/src'
s=(q/'zeros3.go').read_text()
a=s.index('func (c *repReadCache) putDerived(')
b=s.index('\n}',a)+2
f=s[a:b]
k='if cost > c.max/4 {'
assert f.count(k)==1
v='''limit:=c.max/4
 switch v.(type){
 case *repPQRecipe,*repSSRecipe:
  lr431Try.Add(1)
  if lr431BudgetGate.Load()&1!=0{limit=min(limit,int64(768<<10))}
  if cost>limit{lr431Refuse.Add(1)}
 }
 if cost>limit {'''
s=s[:a]+f.replace(k,v,1)+s[b:]
a=s.index('func (c *repReadCache) putRep(')
b=s.index('\n}',a)+2
f=s[a:b]
assert f.count(k)==1
v='''limit:=c.max/4
 if rep.Kind==repKindParquet||rep.Kind==repKindSST{
  lr431WrapperTry.Add(1)
  if lr431BudgetGate.Load()&2!=0{limit=min(limit,int64(768<<10))}
  if cost>limit{lr431WrapperRefuse.Add(1)}
 }
 if cost>limit {'''
s=s[:a]+f.replace(k,v,1)+s[b:]
(p/'src/zeros3.go').write_text(s)
t=(q/'lr428_test.go').read_text().replace('TestLR428NoEligibleReplay','TestLR431NonMonotonicAdmission')
t=t.replace('lr426Mode.Store(7)','l.s.SetWindowCache(0)\n lr426Mode.Store(7)',1)
t=t.replace('func TestLR431NonMonotonicAdmission', 'var lr431Try,lr431Refuse,lr431WrapperTry,lr431WrapperRefuse atomic.Int64\nvar lr431BudgetGate atomic.Int64\nfunc TestLR431NonMonotonicAdmission',1)
for a,b in [
 ('[]int64{4, 8}', '[]int64{3072,3328,3584,3840,4096}'),
 ('[3][3]int64{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}}','[4][4]int64{{0,1,2,3},{1,2,3,0},{2,3,0,1},{3,0,1,2}}'),
 ('(total - ws) << 20','total << 10'),
 ('l.s.SetWindowCache(ws << 20)','lr431BudgetGate.Store(ws)\nprevTry,prevRefuse:=lr431Try.Load(),lr431Refuse.Load()\nprevWtry,prevWrefuse:=lr431WrapperTry.Load(),lr431WrapperRefuse.Load()'),
 ('total<<20','total<<10'),
 ('cap=%d regime=%s round=%d window=%d','cap_kib=%d regime=%s round=%d capped=%d'),
 ('windecode=%d charges=', 'windecode=%d try=%d refuse=%d wtry=%d wrefuse=%d charges='),
 ('win.DecodeNS, maxCap','win.DecodeNS, lr431Try.Load()-prevTry, lr431Refuse.Load()-prevRefuse,lr431WrapperTry.Load()-prevWtry,lr431WrapperRefuse.Load()-prevWrefuse, maxCap'),
]:
 assert t.count(a)==1,a
 t=t.replace(a,b,1)
key='src.close()'
assert t.count(key)==1
t=t.replace(key,'''if f.kind==repKindSST{
  raw,r,e:=repSCparseSSTRecipe(c);mustOK(t,e)
  repSSTPrepareServing(r)
  t.Logf("census sst=%d raw=%d charge=%d rows=%d sides=%d groups=%d trailers=%d digests=%d",i,len(raw),repSSTRetainedCharge(r,raw),len(r.rangeRows)+len(r.Blocks),len(r.rangeExtras),len(r.Groups),len(r.Trailers),len(r.Digests))
 } else {
  raw,r,e:=repSCparseParquetLayout(c,true)
  if e==nil{t.Logf("census parquet=%d raw=%d charge=%d rows=%d cols=%d digests=%d",i,len(raw),repPQProjectedCharge(r),len(r.projectedRows),len(r.Cols),len(r.Digests))}else{t.Logf("census parquet=%d compact unavailable: %v",i,e)}
 }
 src.close()''',1)
(p/'src/lr431_test.go').write_text(t)
