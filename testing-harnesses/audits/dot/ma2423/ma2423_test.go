package main

import (
 "crypto/sha256"
 "fmt"
 "reflect"
 "slices"
 "testing"
)

func ma2423Fixture(t testing.TB,n,m int)(*Store,[]*multipartPart) {
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 s,err:=openStoreWithFeatures(t.TempDir(),true,true,false,false,false,storeResearch{multipartAdopt:true})
 if err!=nil{t.Fatal(err)}
 t.Cleanup(func(){if err:=s.Close();err!=nil{t.Error(err)}})
 if err:=s.CreateBucket("b");err!=nil{t.Fatal(err)}
 body:=b4Body(1624,65536)
 if _,err:=s.PutObject("b","piece",body,"application/octet-stream",nil);err!=nil{t.Fatal(err)}
 _,man,err:=s.HeadObject("b","piece");if err!=nil{t.Fatal(err)}
 if len(man.Chunks)==0{t.Fatal("fixture lacks physical chunks")}
 refs:=make([]chunkRef,0,m*len(man.Chunks))
 for range m {refs=append(refs,man.Chunks...)}
 partHash:=sha256.New();for range m {partHash.Write(body)}
 ph:=fmt.Sprintf("%x",partHash.Sum(nil))
 all:=sha256.New();prev:=""
 parts:=make([]*multipartPart,n)
 for i:=range n {
  for range m{all.Write(body)}
  prefix:=fmt.Sprintf("%x",all.Sum(nil))
  parts[i]=&multipartPart{partNumber:i+1,size:int64(m*len(body)),chunks:refs,proof:&multipartPartProof{Part:ph,Parent:prev,Prefix:prefix,Aligned:true}}
  prev=prefix
 }
 return s,parts
}

func TestMA2423ProvenMultipartRefs(t *testing.T){
 s,parts:=ma2423Fixture(t,17,8)
 for _,p:=range [][]*multipartPart{parts[:1],parts[:2],parts,{} }{
  beforeWant,okWant:=s.ma2423StockProvenMultipart(p,payloadCheck{})
  got,ok:=s.provenMultipart(p,payloadCheck{})
  if ok!=okWant||!reflect.DeepEqual(got,beforeWant){t.Fatal("verified refs or fallback disagree",len(p),ok,okWant)}
  if ok&&len(got.chunks)!=cap(got.chunks){t.Fatal("validated output overreserved")}
 }
 good,ok:=s.provenMultipart(parts,payloadCheck{})
 if !ok||len(good.chunks)!=len(parts)*len(parts[0].chunks){t.Fatal("fixture did not exercise the proven branch")}
 // A normal unaligned predecessor uses the standard reassembly path.
 bad:=slices.Clone(parts)
 p:=*bad[len(bad)-2];pr:=*p.proof;pr.Aligned=false;p.proof=&pr;bad[len(bad)-2]=&p
 if _,ok:=s.provenMultipart(bad,payloadCheck{});ok{t.Fatal("unaligned ordinary multipart should fall back")}
}

var ma2423Sink ingestResult

func BenchmarkMA2423(b *testing.B){
 for _,f:=range [][2]int{{1,1},{16,16},{128,64}} {
  s,parts:=ma2423Fixture(b,f[0],f[1])
  if _,ok:=s.provenMultipart(parts,payloadCheck{});!ok{b.Fatal("bench did not exercise proven path")}
  for _,m:=range []string{"stock","reserve"}{
   b.Run(fmt.Sprintf("%d-by-%d/%s",f[0],f[1],m),func(b *testing.B){
    b.ReportAllocs()
    fn:=s.ma2423StockProvenMultipart
    if m=="reserve"{fn=s.provenMultipart}
    for b.Loop(){
     var ok bool
     ma2423Sink,ok=fn(parts,payloadCheck{});if !ok{b.Fatal("proven path fell back")}
    }
    ma2423Sink=ingestResult{}
   })
  }
 }
}
