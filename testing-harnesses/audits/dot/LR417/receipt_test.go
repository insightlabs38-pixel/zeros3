package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "testing"
)

type lr417Block struct{
 csize,entries,decoded uint32
 side uint32
 trailer [repSStrailerLen]byte
 pred uint8
}
type lr417Extra struct{
 zstd,lz4,cmds []byte
 explicit *repSSExplicit
}
type lr417Compact struct{
 form repSSForm
 size,tail int64
 restart uint32
 blocks []lr417Block
 extras []lr417Extra
 groups []uint32
 trailers []uint64
 digests []repSSID
}
func lr417Slim(r *repSSRecipe)(*lr417Compact,error){
 z:=&lr417Compact{form:r.Form,size:r.Size,tail:r.TailLen,restart:r.RestartInterval,
  blocks:make([]lr417Block,len(r.Blocks)),groups:r.Groups,trailers:r.Trailers,digests:r.Digests}
 for i,v:=range r.Blocks{
  if v.CSize>uint64(^uint32(0))||v.Decoded>uint64(^uint32(0)){return nil,fmt.Errorf("block exceeds projection")}
  b:=&z.blocks[i]
  b.csize,b.entries,b.decoded=uint32(v.CSize),v.Entries,uint32(v.Decoded)
  b.trailer,b.pred=v.Trailer,v.Pred
  if v.Zstd!=nil||v.LZ4!=nil||v.Cmds!=nil||v.Explicit!=nil{
   z.extras=append(z.extras,lr417Extra{v.Zstd,v.LZ4,v.Cmds,v.Explicit})
   b.side=uint32(len(z.extras))
  }
 }
 return z,nil
}
func (z *lr417Compact) inflate()*repSSRecipe{
 r:=&repSSRecipe{Form:z.form,Size:z.size,TailLen:z.tail,RestartInterval:z.restart,
  Blocks:make([]repSSBlockRec,len(z.blocks)),Groups:z.groups,Trailers:z.trailers,Digests:z.digests}
 for i,v:=range z.blocks{
  b:=&r.Blocks[i]
  b.CSize,b.Entries,b.Decoded=uint64(v.csize),v.entries,uint64(v.decoded)
  b.Trailer,b.Pred=v.trailer,v.pred
  if v.side!=0{e:=&z.extras[v.side-1];b.Zstd,b.LZ4,b.Cmds,b.Explicit=e.zstd,e.lz4,e.cmds,e.explicit}
 }
 return r
}
func lr417Held(t *testing.T,c *repCall,compact bool)int64{
 const n=10
 keep:=make([]any,n)
 var a,b runtime.MemStats
 runtime.GC();runtime.ReadMemStats(&a)
 for i:=range keep{
  _,r,e:=repSCparseSSTRecipe(c);mustOK(t,e)
  if compact{
   z,e:=lr417Slim(r);mustOK(t,e);keep[i]=z
  }else{keep[i]=r}
 }
 runtime.GC();runtime.ReadMemStats(&b);runtime.KeepAlive(keep)
 return max(0,(int64(b.HeapAlloc)-int64(a.HeapAlloc))/n)
}
func TestLR417Footprint(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 for i,name:=range []string{"wide_plain","wide_snappy","rocksdb_lz4hc_small"}{
  f,e:=os.ReadFile("../../ma866/data/"+name+".sst");mustOK(t,e)
  key:=fmt.Sprintf("p%d.sst",i);l.put(key,f)
  root,_,e:=l.s.repConstructAt(l.man(key),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindSST{t.Fatal("not native SST")}
  raw,r,e:=repSCparseSSTRecipe(c);mustOK(t,e)
  z,e:=lr417Slim(r);mustOK(t,e)
  y:=z.inflate()
  if !reflect.DeepEqual(y,r){t.Fatal("typed blocks roundtrip differ",name)}
  for _,v:=range [][2]int64{{0,int64(len(f))},{0,4096},{int64(len(f))/4,4096},{int64(len(f))/2,32768},{int64(len(f))-59,4096}}{
   v[1]=min(v[1],int64(len(f))-v[0])
   a,b:=sha256.New(),sha256.New()
   s1,e:=repSSdecodeParsedRange(a,r,c.structuredGet,v[0],v[1],repStructuredSSTLimits());mustOK(t,e)
   s2,e:=repSSdecodeParsedRange(b,y,c.structuredGet,v[0],v[1],repStructuredSSTLimits());mustOK(t,e)
   h:=sha256.Sum256(f[v[0]:v[0]+v[1]])
   if s1!=s2||!bytes.Equal(a.Sum(nil),h[:])||!bytes.Equal(b.Sum(nil),h[:]){t.Fatal("projected replay differs",name,v)}
  }
  t.Logf("file=%s blocks=%d exceptions=%d wire=%d base=%d compact=%d base_heap=%d compact_heap=%d row=%d compact_row=%d",
   name,len(r.Blocks),len(z.extras),len(raw),lr417Charge(r,raw),lr417Charge(z,raw),lr417Held(t,c,false),lr417Held(t,c,true),reflect.TypeOf(repSSBlockRec{}).Size(),reflect.TypeOf(lr417Block{}).Size())
  src.close()
 }
 l.close()
}
