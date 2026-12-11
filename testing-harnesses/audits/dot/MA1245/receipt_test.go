package main

import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "maps"
 "net/http/httptest"
 "os"
 "runtime"
 "sync/atomic"
 "testing"
)

var ma1239Mode atomic.Int64
func TestMA1245StoredMetadataHoldout(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,dense:=range []bool{false,true}{t.Run(fmt.Sprint(dense),func(t *testing.T){
  df21Resident(t,128)
  root:=t.TempDir()
  s,e:=openStoreWith(root,true,true,true);mustOK(t,e)
  mustOK(t,s.CreateBucket("b"))
  var inputs [][]byte
  for i,p:=range []string{"../../lr430/inputs/nginx-1.28.0.tar.gz","../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz"}{
   content,e:=os.ReadFile(p);mustOK(t,e)
   inputs=append(inputs,content)
   _,e=s.PutObject("b",fmt.Sprintf("release-%d",i),content,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
  }
  little,big:=16,14
  if dense{little,big=640,0}
  for i:=range big{
   d:=genRandomBytes(int64(124510+i),7<<20)
   _,e=s.PutObject("b",fmt.Sprintf("large-%02d",i),d,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
  }
  for i:=range little{
   d:=genRandomBytes(int64(124550+i),(i%9+4)<<10)
   _,e=s.PutObject("b",fmt.Sprintf("small-%03d",i),d,"application/octet-stream",nil);mustOK(t,e)
   if i%26==25{s.sealSegments()}
  }
  s.sealSegments();s.locMergeWait();mustOK(t,s.Close())
  _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
  origin:=newDF22Remote(t);df22Init(t,root,origin,"ma1245")
  s=df21Open(t,root);defer s.Close()
  ls:=s.LocatorStats()
  if ls.Runs==0{t.Fatal("required file-backed locator absent",ls)}
  rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
  if !rr.OK(){t.Fatal(rr.Issues)}
  metadata:=ma1239ManifestPacks(s,&rr,1)
  if len(metadata)==0 || !maps.Equal(metadata,ma1239ManifestPacks(s,&rr,2)){t.Fatal("metadata set mismatch",len(metadata))}
  t.Logf("dense=%t physical_runs=%d records=%d manifests=%d chunks=%d kept=%d",dense,ls.Runs,ls.RunRows,rr.manTbl.len(),rr.tbl.len(),len(metadata))
  opt:=DefaultRemoteOffloadOptions();opt.Apply=false;opt.BundleBelow=0
  ma1239Mode.Store(1)
  baseline,e:=s.remoteOffload(opt);mustOK(t,e)
  b,e:=json.Marshal(baseline);mustOK(t,e)
  if baseline.Packs<2||baseline.KeptMetadata==0{t.Fatal("missing dry control",baseline)}
  for pair:=range 5{for arm:=range 2{
   mode:=int64(1+(pair+arm)%2);ma1239Mode.Store(mode)
   runtime.GC()
   var a,z runtime.MemStats;runtime.ReadMemStats(&a);start:=fb13CPU()
   var got RemoteOffloadReport
   for range 8{got,e=s.remoteOffload(opt);mustOK(t,e)}
   timed:=fb13CPU()-start;runtime.ReadMemStats(&z)
   encoded,e:=json.Marshal(got);mustOK(t,e)
   if !bytes.Equal(b,encoded){t.Fatal("complete dry report changed",mode)}
   t.Logf("dense=%t pair=%d mode=%d cpu=%d alloc=%d planned=%d kept=%d",dense,pair,mode,timed,z.TotalAlloc-a.TotalAlloc,got.Packs,got.KeptMetadata)
  }}
  ma1239Mode.Store(2);opt.Apply=true
  result,e:=s.remoteOffload(opt);mustOK(t,e)
  if result.Packs!=baseline.Packs||result.KeptMetadata!=baseline.KeptMetadata||result.ObjectBytes!=result.VerifyBytes{t.Fatal("applied plan changed",result)}
  front,signer:=newTestServerAndSignerFor(t,s)
  server:=httptest.NewServer(front);defer server.Close()
  for i,input:=range inputs{
   for _,start:=range []int{20,len(input)/2,len(input)-4096}{
    response:=doSignedRequest(t,server.Client(),server.URL,signer,"GET",fmt.Sprintf("/b/release-%d",i),nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",start,start+4095)})
    got,e:=io.ReadAll(response.Body);response.Body.Close();mustOK(t,e)
    if response.StatusCode!=206||!bytes.Equal(got,input[start:start+4096]){t.Fatal("signed replay changed",i,start)}
   }
  }
  resultVerify,e:=s.Verify(true);mustOK(t,e);if !resultVerify.OK(){t.Fatal(resultVerify.Issues)}
 })}
}
