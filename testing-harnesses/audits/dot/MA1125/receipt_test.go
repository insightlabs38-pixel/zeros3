package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "testing"
)
func TestMA1125SixProjectedRecipes(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 cases:=[]struct{path,ext string;kind repKind}{
  {"ma863/data/wide_plain.parquet","parquet",repKindParquet},
  {"ma866/data/wide_plain.sst","sst",repKindSST},
  {"ma863/data/wide_snappy.parquet","parquet",repKindParquet},
  {"ma866/data/wide_snappy.sst","sst",repKindSST},
  {"ma1095/fixture/v2-brotli.parquet","parquet",repKindParquet},
  {"ma866/data/rocksdb_lz4hc_small.sst","sst",repKindSST},
 }
 var data [][]byte
 var ids [][32]byte
 for i,p:=range cases{
  d,e:=os.ReadFile("../../"+p.path);mustOK(t,e)
  k:=fmt.Sprintf("k%d.%s",i,p.ext);l.put(k,d)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=p.kind{t.Fatal("not an exact structured object",i)}
  src.close()
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(d),Size:int64(len(d)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  data=append(data,d);ids=append(ids,root.Rep)
 }
 l.reclaim();read:=gf2SignedReader(t,l);cache:=l.s.repCache()
 cache.mu.Lock();old:=cache.max;cache.max=4<<20;cache.mu.Unlock()
 defer func(){cache.purge();cache.mu.Lock();cache.max=old;cache.mu.Unlock()}()
 for j:=0;j<72;j++{
  i:=j%len(cases);d:=data[i];at:=(17+j*93811)%(len(d)-4096)
  if b:=read(fmt.Sprintf("k%d.%s",i,cases[i].ext),at,4096);!bytes.Equal(b,d[at:at+4096]){t.Fatal("mixed compact exact bytes differ",i,j)}
 }
 cache.mu.Lock()
 var pq,ss,wrap int64
 for i,id:=range ids{
  entry,ok:=cache.derived[id];if !ok{cache.mu.Unlock();t.Fatal("missing prepared recipe",i)}
  wrapper,ok:=cache.reps[id];if !ok{cache.mu.Unlock();t.Fatal("missing verified wrapper",i)}
  if entry.cost>cache.max/4||wrapper.cost>cache.max/4{cache.mu.Unlock();t.Fatal("per-entry discipline",i)}
  got:=wrapper.rep
  if cases[i].kind==repKindParquet{
   q,ok:=entry.v.(*repPQRecipe)
   if !ok||q.projectedRows==nil{cache.mu.Unlock();t.Fatal("missing projected rows",i)}
   pq+=entry.cost
  }else{
   q,ok:=entry.v.(*repSSRecipe)
   if !ok||i<4&&q.rangeIndex==nil{cache.mu.Unlock();t.Fatal("missing SST compact rows",i)}
   ss+=entry.cost
  }
  if len(got.Recipe)>=64<<10&&wrapper.cost>=4*int64(len(got.Recipe))+256{cache.mu.Unlock();t.Fatal("large wrapper price not reduced",i)}
  wrap+=wrapper.cost
 }
 total:=cache.cost;cache.mu.Unlock()
 if total>4<<20||pq+ss+wrap>total{t.Fatal("shared capacity exceeded",total)}
 h:=cache.hits.Load();l.verifyOK("six structured recipes")
 if cache.hits.Load()!=h{t.Fatal("Verify reused serving cache")}
 l.close()
 t.Logf("signed=72 typed_recipes=6 wrappers=6 parquet_charge=%d sst_charge=%d wrapper_charge=%d total=%d",pq,ss,wrap,total)
}
