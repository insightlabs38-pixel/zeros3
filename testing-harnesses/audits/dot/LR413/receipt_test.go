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

type lr413Seg struct{
 raw []byte
 page *repPQPage
 layout *repPQlayout
 off,total int64
 vp,lp uint64
 member,compMember,col,present,dict int32
 kind,comp,flags,width uint8
}
type lr413Compact struct {
 size int64
 cols []repPQColRec
 segs []lr413Seg
 digs []repPQID
 version byte
}

func lr413Slim(r *repPQRecipe)(*lr413Compact,int,error) {
 out:=&lr413Compact{r.Size,r.Cols,make([]lr413Seg,len(r.Segs)),r.Digests,r.Ver}
 spilled:=0
 for i,s:=range r.Segs {
  if s.Member<0||s.Member>1<<31-1||s.CompMember<0||s.CompMember>1<<31-1||s.Col<0||s.Col>1<<31-1||s.DictSeg< -1||s.DictSeg>1<<31-1||s.Present<0||s.Present>1<<31-1{return nil,0,fmt.Errorf("segment field too wide")}
  c:=&out.segs[i]
  c.page,c.off,c.total,c.vp,c.lp=s.Page,s.Off,s.Total,s.VPos,s.LPos
  c.member,c.compMember,c.col,c.present,c.dict=int32(s.Member),int32(s.CompMember),int32(s.Col),int32(s.Present),int32(s.DictSeg)
  c.kind,c.comp=s.Kind,s.Comp
  if s.Kind==repPQSegFrame{c.raw=s.Frame}else{c.raw=s.Hdr}
  if s.DictExplicit{c.flags|=1}
  if s.Stream{c.flags|=2}
  if s.Lay.LvlExpl{c.flags|=4}
  if s.Lay.ValExpl{c.flags|=8}
  if s.Lay.ValWidth{c.flags|=16}
  if s.Lay.ValBW<0||s.Lay.ValBW>255{return nil,0,fmt.Errorf("invalid width")}
  c.width=uint8(s.Lay.ValBW)
  if s.Lay.Delta!=nil||s.Lay.LvlHdrs!=nil||s.Lay.LvlPad!=nil||s.Lay.ValHdrs!=nil||s.Lay.ValPad!=nil{
    v:=s.Lay
    c.layout=&v
    spilled++
  }
 }
 return out,spilled,nil
}
func (c *lr413Compact) inflate()*repPQRecipe {
 r:=&repPQRecipe{Size:c.size,Cols:c.cols,Segs:make([]repPQSeg,len(c.segs)),Digests:c.digs,Ver:c.version}
 for i,s:=range c.segs{
  v:=&r.Segs[i]
  v.Kind,v.Comp=s.kind,s.comp
  v.Page,v.Off,v.Total,v.VPos,v.LPos=s.page,s.off,s.total,s.vp,s.lp
  v.Member,v.CompMember,v.Col,v.Present,v.DictSeg=int(s.member),int(s.compMember),int(s.col),int(s.present),int(s.dict)
  if v.Kind==repPQSegFrame{v.Frame=s.raw}else{v.Hdr=s.raw}
  if v.Kind==repPQSegFrameComp{v.Len=s.total}
  v.DictExplicit=s.flags&1!=0
  v.Stream=s.flags&2!=0
  v.Lay=repPQlayout{LvlExpl:s.flags&4!=0,ValExpl:s.flags&8!=0,ValWidth:s.flags&16!=0,ValBW:int(s.width)}
  if s.layout!=nil{v.Lay=*s.layout}
 }
 return r
}
func lr413Heap(t *testing.T,c *repCall,compact bool)int64{
 const n=8
 keep:=make([]any,n);var a,b runtime.MemStats
 runtime.GC();runtime.ReadMemStats(&a)
 for i:=range keep{
  _,r,e:=repSCparseParquetRecipe(c);mustOK(t,e)
  if compact{q,_,e:=lr413Slim(r);mustOK(t,e);keep[i]=q}else{keep[i]=r}
 }
 runtime.GC();runtime.ReadMemStats(&b)
 runtime.KeepAlive(keep)
 return max(0,(int64(b.HeapAlloc)-int64(a.HeapAlloc))/n)
}

func TestLR413Footprint(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 for i,name:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma863/data/pa_rg500.parquet","ma863/source/testdata/p7/pa_brotli_q6.parquet","ma1089/fixtures/wide-v2-snappy.parquet","ma1095/fixture/v2-brotli.parquet"} {
  f,e:=os.ReadFile("../../"+name);mustOK(t,e)
  key:=fmt.Sprintf("p%d.parquet",i);l.put(key,f)
  root,_,e:=l.s.repConstructAt(l.man(key),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindParquet{t.Fatal("fixture not admitted to actual Parquet",name)}
  raw,r,e:=repSCparseParquetRecipe(c);mustOK(t,e)
  slim,spill,e:=lr413Slim(r);mustOK(t,e)
  back:=slim.inflate()
  if !reflect.DeepEqual(r,back){t.Fatal("derived structural representation differs",name)}
  for _,at:=range []int64{0,int64(len(f))/4,int64(len(f))/3,int64(len(f))-4096}{
   n:=min(int64(4096),int64(len(f))-at)
   hash:=sha256.New()
   st,e:=repPQdecodeRange(hash,back,c.structuredGet,at,n,repStructuredParquetLimits());mustOK(t,e)
   d:=sha256.Sum256(f[at:at+n])
   if !bytes.Equal(d[:],hash.Sum(nil)){t.Fatal("reconstruction differs",name,at,st)}
  }
  t.Logf("file=%s nseg=%d spill=%d wire=%d base=%d compact=%d base_heap=%d compact_heap=%d struct_bytes=%d slim_bytes=%d",name,len(r.Segs),spill,len(raw),lr413Charge(r,raw),lr413Charge(slim,raw),lr413Heap(t,c,false),lr413Heap(t,c,true),reflect.TypeOf(repPQSeg{}).Size(),reflect.TypeOf(lr413Seg{}).Size())
  src.close()
 }
 l.close()
}
