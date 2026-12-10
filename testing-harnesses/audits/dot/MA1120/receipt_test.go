package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "testing"
)
func TestMA1120SSTServingMemo(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 var data [][]byte
 var keys [][32]byte
 for i,f:=range []string{"wide_plain","wide_snappy","rocksdb_lz4hc_small"}{
  b,e:=os.ReadFile("../../ma866/data/"+f+".sst");mustOK(t,e)
  name:=fmt.Sprintf("sst%d.sst",i);l.put(name,b)
  root,_,e:=l.s.repConstructAt(l.man(name),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindSST{t.Fatal("not actual SST")}
  raw,e:=repSCsstRecipe(c);mustOK(t,e)
  parsed,e:=repSSParseRecipe(raw,repStructuredSSTLimits());mustOK(t,e)
  repSSTPrepareServing(parsed)
  for _,at:=range []int64{0,int64(len(b))/3,int64(len(b))-93,int64(len(b))}{
   n:=min(int64(4096),int64(len(b))-at)
   var a bytes.Buffer
   legacy,e:=repSSDecodeRange(&a,raw,c.structuredGet,at,n,repStructuredSSTLimits());mustOK(t,e)
   want,typed,e:=repSCReadSSTRange(c,at,n);mustOK(t,e)
   var z bytes.Buffer
   compact,e:=repSSdecodeParsedRange(&z,parsed,c.structuredGet,at,n,repStructuredSSTLimits());mustOK(t,e)
   if compact!=legacy||!bytes.Equal(z.Bytes(),a.Bytes()){t.Fatal("compact bytes or component reads differ",f,at)}
   if !(legacy==typed&&bytes.Equal(a.Bytes(),want)&&bytes.Equal(want,b[at:at+n])){t.Fatal("native range identity failed",f,at)}
  }
  src.close()
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  keys=append(keys,root.Rep);data=append(data,b)
 }
 l.reclaim()
 read:=gf2SignedReader(t,l)
 cache:=l.s.repCache()
 cache.mu.Lock();prior:=cache.max;cache.max=4<<20;cache.mu.Unlock()
 defer func(){cache.purge();cache.mu.Lock();cache.max=prior;cache.mu.Unlock()}()
 for j:=0;j<54;j++ {
  i:=j%len(data);b:=data[i];at:=(80+j*77141)%(len(b)-4096)
  if y:=read(fmt.Sprintf("sst%d.sst",i),at,4096);!bytes.Equal(y,b[at:at+4096]){t.Fatal("signed range changed",i,j)}
 }
 cache.mu.Lock()
 var typed int64
 for i,key:=range keys{
  e,ok:=cache.derived[key]
  if !ok{cache.mu.Unlock();t.Fatal("missing signed range memo")}
  v,ok:=e.v.(*repSSRecipe)
  if !ok||v.Size<=0{cache.mu.Unlock();t.Fatal("wrong cache payload")}
  if i<2&&(v.rangeIndex==nil||len(v.rangeRows)!=8192||len(v.Blocks)!=0){cache.mu.Unlock();t.Fatal("wide memo not projected",i)}
  if e.cost>1<<20{cache.mu.Unlock();t.Fatal("entry over tested limit",i,e.cost)}
  typed+=e.cost
 }
 total:=cache.cost;cache.mu.Unlock()
 if typed>total||total>4<<20{t.Fatal("native charge over limit")}
 hits:=cache.hits.Load()
 l.verifyOK("native SST typed serving")
 if cache.hits.Load()!=hits{t.Fatal("deep Verify used serving cache")}
 l.close()
 t.Logf("signed=54 objects=%d charge_typed=%d charge_total=%d",len(keys),typed,total)
}
