package main

import(
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "fmt"
 "io"
 "math/rand/v2"
 "os"
 "reflect"
 "sync/atomic"
 "testing"
)
var ma1080Mode atomic.Int64
func TestMA1080ActualStripesAndV2(t *testing.T){
 for _,name:=range []string{"byte_stream_split.zstd.parquet","byte_stream_split_extended.gzip.parquet","datapage_v2.snappy.parquet","page_v2_empty_compressed.parquet"}{
  f,e:=os.ReadFile("../fixtures/"+name);mustOK(t,e)
  rd:=bytes.NewReader(f);p,e:=repPQOpen(rd,int64(len(f)),repPQLimits{});mustOK(t,e)
  seen,admitted:=0,0
  for _,g:=range p.RowGroups{for i:=range g.Chunks{
   ch:=&g.Chunks[i]
   c:=p.Columns[ch.Col];spec:=repPQcolSpec{Phys:c.Phys,TypeLen:c.TypeLen,MaxDef:c.MaxDef}
   e:=p.Pages(rd,ch,func(pg *repPQPage,hdr []byte)error{
    if pg.Enc!=repPQEncByteStrSplt&&pg.Type!=repPQPageDataV2{return nil}
    seen++
    stored,e:=repPQReadPayload(rd,pg);if e!=nil{return e}
    a:=0;if pg.Type==repPQPageDataV2{a=int(pg.DefLen+pg.RepLen)}
    cp:=repPQNewCompressor(ch.Codec,repPQLimits{})
    var body []byte
    var cr repPQCompRec
    if ch.Codec==repPQCodecGzip {
      // Gzip container is outside the native exact predictor; decode only for producer stripe parity.
      rz,e:=gzip.NewReader(bytes.NewReader(stored[a:]));if e!=nil{return e}
      body,e=io.ReadAll(rz);if e!=nil{return e};if e=rz.Close();e!=nil{return e}
    }else if pg.Type==repPQPageDataV2&&!pg.IsComp{
      body=stored[a:];cr=repPQCompRec{ID:repPQCompNone};admitted++
    }else{
      body,cr,e=cp.Analyze(stored[a:],int64(pg.Uncomp)-int64(a))
      if e!=nil{t.Logf("native skip %s: %v",name,e);return nil}
      admitted++
    }
    if pg.Type==repPQPageDataV2&&ch.Codec!=repPQCodecGzip{
     for _,m:=range []int64{0,4}{
      ma1080Mode.Store(m)
      out,e:=repPQpageFinish(cp,&repPQpageJob{s:&repPQSeg{Hdr:hdr,Page:pg},levels:stored[:a],values:body,rec:cr})
      if e!=nil{return e}
      if !bytes.Equal(out,bytes.Join([][]byte{hdr,stored},nil)){t.Fatal(name,"real V2 bytes differ")}
     }
    }
    if pg.Enc!=repPQEncByteStrSplt{return nil}
    lev,val:=stored[:a],body
    if pg.Type!=repPQPageDataV2{lev,val,e=repPQsplitV1(spec,body);if e!=nil{return e}}
    var want repPQrecs
    for _,m:=range []int64{0,1,2,3,0}{
     ma1080Mode.Store(m)
     pc,lay,e:=repPQdecodePage(pg,spec,nil,lev,val,repPQLimits{}.norm());if e!=nil{return e}
     if want.buf==nil{want=pc.vals}
     if !reflect.DeepEqual(want,pc.vals){t.Fatal("physical decoded value bits differ")}
     got,ok:=repPQencodeValues(pg,spec,nil,&pc,lay)
     if !ok||!bytes.Equal(got,val){t.Fatal("producer stripe changed")}
    }
    return nil
   });if e!=nil{t.Fatal(name,e)}
  }}
  if seen==0{t.Fatal(name,"no relevant page")}
  t.Logf("file=%s pages=%d native=%d input=%x",name,seen,admitted,sha256.Sum256(f))
 }
}
func BenchmarkMA1080Transpose(b *testing.B){
 for _,w:=range []int{2,4,5,8,12,16}{
  n:=32768; r:=rand.New(rand.NewPCG(18,22));src:=make([]byte,n*w);for j:=range src{src[j]=byte(r.Uint32())}
  pg:=&repPQPage{Type:repPQPageDataV2,Enc:repPQEncByteStrSplt,NumValues:int32(n)}
  c:=repPQcolSpec{Phys:repPQTFixedLen,TypeLen:w}
  pc:=repPQpageContent{present:n,vals:repPQrecs{fixed:w,buf:src,n:n}}
  ma1080Mode.Store(0);exact,ok:=repPQencodeValues(pg,c,nil,&pc,repPQlayout{});if !ok{b.Fatal("stock failed")}
  for _,m:=range []int64{1,2,3}{
   ma1080Mode.Store(m)
   z,ok:=repPQencodeValues(pg,c,nil,&pc,repPQlayout{})
   if !ok||!bytes.Equal(z,exact){b.Fatal("stripe differs")}
   a,_,e:=repPQdecodePage(pg,c,nil,nil,z,repPQLimits{}.norm());if e!=nil||!bytes.Equal(a.vals.buf,src){b.Fatal("rejoin differs",e)}
  }
  for d:=0;d<2;d++{for i,m:=range []int64{0,1,2,0}{
   b.Run(fmt.Sprintf("w%d/d%d/%d-m%d",w,d,i,m),func(b *testing.B){
    ma1080Mode.Store(m);b.SetBytes(int64(len(src)));b.ReportAllocs()
    for b.Loop(){if d==0{
     _,ok:=repPQencodeValues(pg,c,nil,&pc,repPQlayout{});if !ok{b.Fatal("encode failed")}
    }else{if _,_,e:=repPQdecodePage(pg,c,nil,nil,exact,repPQLimits{}.norm());e!=nil{b.Fatal(e)}}}
   })
  }}
 }
}
