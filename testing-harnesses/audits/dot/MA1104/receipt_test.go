package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "testing"
)

func TestMA1104CleanAdmission(t *testing.T){
 l:=newAuthLab(t)
 var wants [][]byte;var ids [][32]byte
 for i:=0;i<12;i++{
  f,e:=os.ReadFile(fmt.Sprintf("../../ma1102/cold/wide-%02d.parquet",i));mustOK(t,e)
  k:=fmt.Sprintf("x%d.parquet",i);l.put(k,f)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  for _,old:=range ids{if old==root.Rep{t.Fatal("nonunique metadata root")}}
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(f),Size:int64(len(f)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  wants=append(wants,f);ids=append(ids,root.Rep)
 }
 l.reclaim()
 r:=gf2SignedReader(t,l)
 cache:=l.s.repCache()
 cache.mu.Lock();prior:=cache.max;cache.max=4<<20;cache.mu.Unlock()
 defer func(){cache.purge();cache.mu.Lock();cache.max=prior;cache.mu.Unlock()}()
 get:=func(i,off int){
  t.Helper()
  b:=wants[i]
  if x:=r(fmt.Sprintf("x%d.parquet",i),off,4096);!bytes.Equal(x,b[off:off+4096]){t.Fatal("signed bytes differ",i,off)}
 }
 count:=func()int{
  cache.mu.Lock();defer cache.mu.Unlock()
  n:=0
  for _,d:=range cache.derived{if _,ok:=d.v.(*repPQRecipe);ok{n++}}
  if cache.cost>cache.max{t.Fatal("shared cache exceeded cap")}
  return n
 }
 cache.purge()
 for i:=range wants{get(i,i*123)}
 if count()!=0{t.Fatal("one-off root was admitted")}
 cache.purge()
 j:=1
 for j<len(ids)&&(ids[j][0]&127)==(ids[0][0]&127){j++}
 if j==len(ids){t.Fatal("fixture needs two distinct observation slots")}
 hot:=map[[32]byte]bool{ids[0]:true,ids[j]:true}
 for i:=0;i<8;i++{get(0,7+i*89);get(j,43+i*91)}
 if n:=count();n!=2{t.Fatalf("hot roots not retained: %d",n)}
 for i:=1;i<12;i++{if i!=j{get(i,i*177)}}
 cache.mu.Lock()
 for id,d:=range cache.derived{
  if _,ok:=d.v.(*repPQRecipe);ok&&!hot[id]{cache.mu.Unlock();t.Fatal("cold compact metadata admitted")}
 }
 cache.mu.Unlock()
 for i:=0;i<6;i++{get(0,13+i*99);get(j,74+i*101)}
 for _,i:=range []int{0,j}{if r,ok:=cache.getDerived(ids[i]).(*repPQRecipe);!ok||r.compactSegs==nil{t.Fatal("hot compact metadata did not return")}}
 hits:=cache.hits.Load()
 l.verifyOK("repeated compact metadata")
 if cache.hits.Load()!=hits{t.Fatal("Verify reused serving metadata")}
 cache.purge()
 cache.mu.Lock();cleared:=cache.parquetRecent==nil;cache.mu.Unlock()
 if !cleared{t.Fatal("ghost did not reset")}
 l.close()
}
