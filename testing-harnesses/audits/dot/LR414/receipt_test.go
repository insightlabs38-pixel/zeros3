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

type lr414Seg struct{
 start,count uint32
 off,total int64
 vp,lp uint64
 layout *repPQlayout
 member,compMember,column,present,dict int32
 values,compressed int32
 kind,comp,flags,width,pageType,encoding uint8
}
type lr414Compact struct{
 size int64
 raw []byte
 cols []repPQColRec
 segs []lr414Seg
 digs []repPQID
 version byte
}
func lr414Slim(r *repPQRecipe,raw []byte)(*lr414Compact,int,error){
 out:=&lr414Compact{r.Size,raw,r.Cols,make([]lr414Seg,len(r.Segs)),r.Digests,r.Ver}
 rawAt:=reflect.ValueOf(raw).Pointer()
 spill:=0
 for i,s:=range r.Segs{
  if s.Member<0||s.Member>1<<31-1||s.CompMember<0||s.CompMember>1<<31-1||s.Col<0||s.Col>1<<31-1||s.Present<0||s.Present>1<<31-1||s.DictSeg< -1||s.DictSeg>1<<31-1{return nil,0,fmt.Errorf("index outside projection")}
  var rb []byte
  if s.Kind==repPQSegFrame{rb=s.Frame}else{rb=s.Hdr}
  at:=0
  if len(rb)>0{
   q:=reflect.ValueOf(rb).Pointer()
   if q<rawAt||q-rawAt>uintptr(len(raw))||len(rb)>len(raw)-int(q-rawAt){return nil,0,fmt.Errorf("segment payload not a raw view")}
   at=int(q-rawAt)
  }
  c:=&out.segs[i]
  c.start,c.count=uint32(at),uint32(len(rb))
  c.off,c.total,c.vp,c.lp=s.Off,s.Total,s.VPos,s.LPos
  c.member,c.compMember,c.column,c.present,c.dict=int32(s.Member),int32(s.CompMember),int32(s.Col),int32(s.Present),int32(s.DictSeg)
  c.kind,c.comp=s.Kind,s.Comp
  if s.DictExplicit{c.flags|=1};if s.Stream{c.flags|=2}
  if s.Lay.LvlExpl{c.flags|=4};if s.Lay.ValExpl{c.flags|=8};if s.Lay.ValWidth{c.flags|=16}
  if s.Lay.ValBW<0||s.Lay.ValBW>255{return nil,0,fmt.Errorf("invalid bit width")}
  c.width=uint8(s.Lay.ValBW)
  if s.Lay.Delta!=nil||s.Lay.LvlHdrs!=nil||s.Lay.LvlPad!=nil||s.Lay.ValHdrs!=nil||s.Lay.ValPad!=nil{
   v:=s.Lay;c.layout=&v;spill++
  }
  if pg:=s.Page;pg!=nil{
   if pg.Type<0||pg.Type>255||pg.Enc<0||pg.Enc>255{return nil,0,fmt.Errorf("page type outside projection")}
   c.flags|=32
   c.values,c.compressed,c.pageType,c.encoding=pg.NumValues,pg.Comp,uint8(pg.Type),uint8(pg.Enc)
  }
 }
 return out,spill,nil
}
func (z *lr414Compact) inflate()*repPQRecipe{
 r:=&repPQRecipe{Size:z.size,Cols:z.cols,Segs:make([]repPQSeg,len(z.segs)),Digests:z.digs,Ver:z.version}
 for i,q:=range z.segs{
  s:=&r.Segs[i]
  s.Off,s.Total,s.VPos,s.LPos=q.off,q.total,q.vp,q.lp
  s.Member,s.CompMember,s.Col,s.Present,s.DictSeg=int(q.member),int(q.compMember),int(q.column),int(q.present),int(q.dict)
  s.Kind,s.Comp=q.kind,q.comp
  if q.count>0{b:=z.raw[q.start:q.start+q.count];if s.Kind==repPQSegFrame{s.Frame=b}else{s.Hdr=b}}
  if s.Kind==repPQSegFrameComp{s.Len=s.Total}
  s.DictExplicit=q.flags&1!=0;s.Stream=q.flags&2!=0
  if q.layout!=nil{s.Lay=*q.layout}else{s.Lay=repPQlayout{LvlExpl:q.flags&4!=0,ValExpl:q.flags&8!=0,ValWidth:q.flags&16!=0,ValBW:int(q.width)}}
  if q.flags&32!=0{s.Page=&repPQPage{NumValues:q.values,Comp:q.compressed,Type:int32(q.pageType),Enc:int32(q.encoding)}}
 }
 return r
}

func TestLR414Footprint(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 for i,name:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma863/data/pa_rg500.parquet","ma863/source/testdata/p7/pa_brotli_q6.parquet","ma1089/fixtures/wide-v2-snappy.parquet","ma1095/fixture/v2-brotli.parquet"} {
  f,e:=os.ReadFile("../../"+name);mustOK(t,e)
  key:=fmt.Sprintf("p%d.parquet",i);l.put(key,f)
  root,_,e:=l.s.repConstructAt(l.man(key),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindParquet{t.Fatal("not Parquet",name)}
  raw,r,e:=repSCparseParquetRecipe(c);mustOK(t,e)
  z,spill,e:=lr414Slim(r,raw);mustOK(t,e)
  y:=z.inflate()
  t.Setenv("ZEROS3_PQ_WORKERS","4")
  for _,q:=range [][2]int64{{0,int64(len(f))},{0,4096},{int64(len(f))/3,4096},{int64(len(f))/2,32768},{int64(len(f))-4096,4096}}{
   q[1]=min(q[1],int64(len(f))-q[0])
   a,b:=sha256.New(),sha256.New()
   s1,e:=repPQdecodeRange(a,r,c.structuredGet,q[0],q[1],repStructuredParquetLimits());mustOK(t,e)
   s2,e:=repPQdecodeRange(b,y,c.structuredGet,q[0],q[1],repStructuredParquetLimits());mustOK(t,e)
   d:=sha256.Sum256(f[q[0]:q[0]+q[1]])
   if s1!=s2||!bytes.Equal(a.Sum(nil),d[:])||!bytes.Equal(b.Sum(nil),d[:]){t.Fatal("projected replay differs",name,q)}
  }
  const n=8
  held:=make([]*lr414Compact,n)
  var a,b runtime.MemStats
  runtime.GC();runtime.ReadMemStats(&a)
  for j:=range held{
   v,p,e:=repSCparseParquetRecipe(c);mustOK(t,e)
   held[j],_,e=lr414Slim(p,v);mustOK(t,e)
  }
  runtime.GC();runtime.ReadMemStats(&b);runtime.KeepAlive(held)
  t.Logf("file=%s segs=%d spill=%d wire=%d base=%d projected=%d projected_heap=%d row=%d",name,len(r.Segs),spill,len(raw),lr414Charge(r,raw),lr414Charge(z,raw),max(0,(int64(b.HeapAlloc)-int64(a.HeapAlloc))/n),reflect.TypeOf(lr414Seg{}).Size())
  src.close()
 }
 l.close()
}
