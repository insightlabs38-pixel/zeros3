from pathlib import Path
s=Path("ma876/src/zeros3.go").read_text().replace("ma876","ma883")
i=s.index("type repReadCache struct {")
s=s[:i]+s[i:].replace("type repReadCache struct {","type repReadCache struct {\n ma883Last [32]byte\n ma883Streak uint8",1)
i=s.index("func ma883Plan(");j=s.index("func ma883SparePut(",i);a=s[i:j]
old="use:=ma883Mode.Load()!=0 && cache!=nil"
if old not in a:old="use := ma883Mode.Load()!=0 && cache != nil"
if old not in a:old="use := ma883Mode.Load() != 0 && cache != nil"
assert a.count(old)==1
a=a.replace(old,"mode:=ma883Mode.Load()\n use:=mode!=0 && cache!=nil\n swap:=false",1)
one=next(l for l in a.splitlines() if "cache.getDerived(c.ID).(*repSSRecipe)" in l)
a=a.replace(one,"  var entry any\n  if mode==3 {entry,swap=ma883Lookup(cache,c.ID)}else{entry=cache.getDerived(c.ID)}\n  if q,ok:=entry.(*repSSRecipe);ok {",1)
assert a.count("if ma883Mode.Load() == 2 {")==1
a=a.replace("if ma883Mode.Load() == 2 {","if mode >= 2 {",1).replace("ma883SparePut(cache, c.ID, q, cost)","ma883SparePut(cache,c.ID,q,cost,swap)",1)
assert "ma883SparePut(cache,c.ID,q,cost,swap)" in a
s=s[:i]+a+s[j:]
i=s.index("func ma883SparePut(");j=s.index("// Structured policy",i)
s=s[:i]+"""
var ma883Swaps atomic.Int64

func ma883Lookup(cache *repReadCache,id [32]byte)(any,bool){
 cache.mu.Lock()
 defer cache.mu.Unlock()
 if cache.ma883Last==id {
  if cache.ma883Streak<3 {cache.ma883Streak++}
 }else{cache.ma883Last=id;cache.ma883Streak=1}
 if e,ok:=cache.derived[id];ok {cache.hits.Add(1);return e.v,false}
 return nil,cache.ma883Streak>=3
}

func ma883SparePut(cache *repReadCache,id [32]byte,plan *repSSRecipe,cost int64,swap bool) {
 cache.mu.Lock()
 defer cache.mu.Unlock()
 cap:=cache.max/4
 if cost>cap {return}
 if _,ok:=cache.reps[id];!ok{return}
 if _,ok:=cache.derived[id];ok{return}
 keep:=int64(0)
 for _,e:=range cache.derived {
  if _,ok:=e.v.(*repSSRecipe);ok {keep+=e.cost}
 }
 if keep+cost>cap || cache.cost+cost>cache.max {
  if !swap{return}
  victim:=-1
  for i,k:=range cache.order {
   if !k.derived {continue}
   e,ok:=cache.derived[k.id]
   if !ok {continue}
   if _,ok:=e.v.(*repSSRecipe);!ok{continue}
   if keep+cost-e.cost<=cap && cache.cost+cost-e.cost<=cache.max {
    victim=i
    delete(cache.derived,k.id)
    cache.cost-=e.cost
    break
   }
  }
  if victim<0{return}
  copy(cache.order[victim:],cache.order[victim+1:])
  cache.order[len(cache.order)-1]=repCacheKey{}
  cache.order=cache.order[:len(cache.order)-1]
  ma883Swaps.Add(1)
 }
 cache.derived[id]=repCacheDerived{v:plan,cost:cost}
 cache.cost+=cost
 cache.order=append(cache.order,repCacheKey{id:id,derived:true})
}

"""+s[j:]
Path("ma883/src/zeros3.go").write_text(s)
