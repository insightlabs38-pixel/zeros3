//go:build linux

package main

import (
 "bytes"
 "fmt"
 "io"
 "testing"
)

func TestMA2357MixedMetadataOffload(t *testing.T){
 g1CDCSpecific(t,"layout")
 prev:=smallObjectSegments
 defer func(){smallObjectSegments=prev}()
 // Keep a separately written, eligible versioned data cohort and an actual
 // inline-manifest cohort. The retained segment is not an output-only control.
 smallObjectSegments=false
 dir,bodies:=df22Store(t,16,1_200_000)
 h,e:=OpenStore(dir);mustOK(t,e)
 // The writer policy is captured at open, so enable before opening for small bodies.
 mustOK(t,h.Close())
 smallObjectSegments=true
 h,e=OpenStore(dir);mustOK(t,e)
 for i:=range 24{
  _,e=h.PutObject("b",fmt.Sprintf("inline-%03d",i),[]byte(fmt.Sprintf("inline value %03d",i)),"application/octet-stream",nil);mustOK(t,e)
 }
 h.sealSegments();mustOK(t,h.Close())
 _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 back:=newDF22Remote(t);df22Init(t,dir,back,"ma2357")
 s,e:=OpenStore(dir);mustOK(t,e);defer func(){s.Close()}()
 opt:=DefaultRemoteOffloadOptions()
 report,e:=s.remoteOffload(opt);mustOK(t,e)
 if report.KeptMetadata<1||report.Packs<1{t.Fatalf("metadata/data fixtures not exercised: %+v",report)}
 opt.Apply=true
 got,e:=s.remoteOffload(opt);mustOK(t,e)
 if got.Packs!=report.Packs || got.Objects!=report.Objects || got.KeptMetadata!=report.KeptMetadata || got.VerifyBytes!=got.ObjectBytes{t.Fatalf("applied plan differs: plan=%+v applied=%+v",report,got)}
 df22ReadAll(t,s,bodies)
 mustOK(t,s.Close())
 s,e=OpenStore(dir);mustOK(t,e)
 const key="inline-023"
 entry,man,e:=s.headServed("b",key);mustOK(t,e)
 rd:=s.openServedReader(man,byteRange{0,entry.size-1})
 defer rd.close()
 raw,e:=rd.next();mustOK(t,e)
 if !bytes.Equal(raw,[]byte("inline value 023")){t.Fatal("metadata or data changed after reopen")}
 if _,e=rd.next();e!=io.EOF{t.Fatal("incorrect response EOF",e)}
 if v,e:=s.Verify(false);e!=nil||!v.OK(){t.Fatalf("liveness changed after reopen: %v %v",v.OK(),e)}
}
