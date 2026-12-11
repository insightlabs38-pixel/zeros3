package main

import (
 "bytes"
 "fmt"
 "io"
 "net/http/httptest"
 "testing"
)

func TestMA1236ClippedScanClasses(t *testing.T) {
 const k=1<<10
 const m=1<<20
 for _,x:=range []struct{size,win,cap int64; class int}{
  {1,4*m,128*k,0},{128*k,4*m,128*k,0},{128*k+1,4*m,512*k,1},
  {512*k,4*m,512*k,1},{512*k+1,4*m,2*m,2},{2*m,4*m,2*m,2},
  {2*m+1,4*m,4*m,-1},{4*m,4*m,4*m,-1},{4*m+1,8*m,8*m,-1},
  {1,128*k,128*k,-1},{1,64*k,64*k,-1},{512*k+1,m,m,-1},
 } {
  got,p:=clipScanBuffer(x.size,x.win)
  if got!=x.cap || x.class<0&&p!=nil || x.class>=0&&p!=&remoteScanClippedBufs[x.class]{
   t.Fatalf("slab for %d/%d: %d, %p; expected %d class %d",x.size,x.win,got,p,x.cap,x.class)
  }
 }
}
func TestMA1236ClippedAndFullScanProof(t *testing.T) {
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false;t.Cleanup(func(){smallObjectSegments=old})
 d:=t.TempDir()
 s,e:=OpenStore(d);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 bodies:=[][]byte{genRandomBytes(123601,768<<10),genRandomBytes(123602,1320<<10),genRandomBytes(123603,6<<20)}
 for i,body:=range bodies{_,e=s.PutObject("b",fmt.Sprintf("k%d",i),body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()}
 mustOK(t,s.Close())
 _,e=tierMove(d,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 be:=newDF22Remote(t);s=df23Offload(t,d,be,"")
 exercised:=map[int64]int{}
 for _,pk:=range s.packSnap().packs{
  if remoteBodyAt(pk.path)==nil{continue}
  f,e:=openPackScan(pk.path);mustOK(t,e)
  small:=make([]byte,17)
  _,e=io.ReadFull(f,small);mustOK(t,e)
  if f.cur==nil{t.Fatal("leased scan window missing")}
  size:=int64(len(f.cur.data))
  want:=remoteScanWindow
  if size<=128<<10{want=128<<10}else if size<=512<<10{want=512<<10}else if size<=2<<20{want=2<<20}
  if int64(cap(*f.cur.buf))!=want || f.cur.charge!=remoteScanWindow {t.Fatal("wrong slab or charge",size,cap(*f.cur.buf),f.cur.charge,want)}
  exercised[want]++
  mustOK(t,f.Close())
  if remoteScanHeld.Load()!=0{t.Fatal("window charge not returned")}
 }
 if exercised[2<<20]<1 || exercised[4<<20]<1{t.Fatal("clipped and full controls missing",exercised)}
 r,e:=s.remoteRecall(nil,true);mustOK(t,e)
 if r.Packs==0{t.Fatal("recall control did not run")}
 mustOK(t,s.Close());closeRemoteStore(d)
 s,e=OpenStore(d);mustOK(t,e);defer s.Close()
 h,signer:=newTestServerAndSignerFor(t,s);serve:=httptest.NewServer(h);defer serve.Close()
 total:=0
 for i,want:=range bodies{
  for j:=range 12{
   start:=127+j*41937
   req:=doSignedRequest(t,serve.Client(),serve.URL,signer,"GET",fmt.Sprintf("/b/k%d",i),nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",start,start+4095)})
   got,e:=io.ReadAll(req.Body);req.Body.Close();mustOK(t,e)
   if req.StatusCode!=206||!bytes.Equal(got,want[start:start+4096]){t.Fatal("recalled bytes changed",i,j)}
   total++
  }
 }
 t.Logf("exact signed=%d recalled=%d exercised=%v",total,r.Packs,exercised)
}
