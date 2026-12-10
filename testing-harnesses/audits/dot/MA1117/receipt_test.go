package main

import(
 "bytes"
 "crypto/sha256"
 "os"
 "fmt"
 "testing"
)

func TestMA1117ServingCompact(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 var data [][]byte;var keys [][32]byte
 for i,name:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma1095/fixture/v2-brotli.parquet"}{
  b,e:=os.ReadFile("../../"+name);mustOK(t,e)
  key:=fmt.Sprintf("typed-%d.parquet",i);l.put(key,b)
  root,_,e:=l.s.repConstructAt(l.man(key),nil,nil,0,true);mustOK(t,e)
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  data=append(data,b);keys=append(keys,root.Rep)
 }
 l.reclaim();reader:=gf2SignedReader(t,l)
 cache:=l.s.repCache()
 cache.mu.Lock();prior:=cache.max;cache.max=2<<20;cache.mu.Unlock()
 defer func(){cache.purge();cache.mu.Lock();cache.max=prior;cache.mu.Unlock()}()
 for _,d:=range data{if len(d)<4096{t.Fatal("short signed fixture")}}
 for j:=0;j<36;j++{
  i:=j%len(data)
  d:=data[i];off:=(j*14177+17)%(len(d)-4096)
  if b:=reader(fmt.Sprintf("typed-%d.parquet",i),off,4096);!bytes.Equal(b,d[off:off+4096]){t.Fatal("signed compact output differs",i,j)}
 }
 cache.mu.Lock()
 var pq int64
 for _,k:=range keys{
  if e,ok:=cache.reps[k];!ok||e.cost>cache.max/4{cache.mu.Unlock();t.Fatal("verified wrapper not admitted",k)}
  v,ok:=cache.derived[k]
  if !ok{cache.mu.Unlock();t.Fatal("not resident",k)}
  r,ok:=v.v.(*repPQRecipe)
  if !ok||r.projectedRows==nil||len(r.Segs)!=0{cache.mu.Unlock();t.Fatal("not compact",k)}
  pq+=v.cost
 }
 total:=cache.cost
 cache.mu.Unlock()
 if total>2<<20||pq>total{t.Fatal("cache over cap")}
 hits:=cache.hits.Load()
 l.verifyOK("compact serving qualification")
 if cache.hits.Load()!=hits{t.Fatal("Verify uses serving cache")}
 l.close()
 t.Logf("signed=36 wrappers_and_projections=%d typed_charge=%d total_charge=%d",len(keys),pq,total)
}
