from pathlib import Path
s=Path("ma871/src/zeros3.go").read_text().replace("ma871","ma876")
s=s.replace("var ma876Enabled atomic.Bool","var ma876Mode atomic.Int32")
s=s.replace("use:=ma876Enabled.Load() && cache!=nil","use:=ma876Mode.Load()!=0 && cache!=nil")
if "ma876Enabled.Load()" in s:
 s=s.replace("ma876Enabled.Load() && cache != nil","ma876Mode.Load()!=0 && cache != nil")
old="cache.putDerived(c.ID, q, cost)"
if old not in s:old="cache.putDerived(c.ID,q,cost)"
assert s.count(old)==1 and "ma876Enabled" not in s
s=s.replace(old,"if ma876Mode.Load()==2 {ma876SparePut(cache,c.ID,q,cost)}else{"+old+"}",1)
mark="\n// Structured policy bounds"
assert s.count(mark)==1
s=s.replace(mark,"""
func ma876SparePut(cache *repReadCache,id [32]byte,plan *repSSRecipe,cost int64) {
 cache.mu.Lock()
 defer cache.mu.Unlock()
 if cost>cache.max/4 || cache.cost+cost>cache.max {return}
 if _,ok:=cache.reps[id];!ok{return}
 if _,ok:=cache.derived[id];ok{return}
 keep:=int64(0)
 for _,e:=range cache.derived {
  if _,ok:=e.v.(*repSSRecipe);ok {keep+=e.cost}
 }
 if keep+cost>cache.max/4{return}
 cache.derived[id]=repCacheDerived{v:plan,cost:cost}
 cache.cost+=cost
 cache.order=append(cache.order,repCacheKey{id:id,derived:true})
}
"""+mark,1)
Path("ma876/src/zeros3.go").write_text(s)
