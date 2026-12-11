package main

import(
 "bytes"
 "fmt"
 "io"
 "net/http/httptest"
 "testing"
)
func TestMA1257OrdinaryPackUpload(t *testing.T){
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false;t.Cleanup(func(){smallObjectSegments=old})
 for _,lane:=range []struct{name string; count,size int}{
  {"single",1,5<<20},{"bundle",2,1250<<10},{"multipart",1,19<<20},
 }{t.Run(lane.name,func(t *testing.T){
  dir:=t.TempDir()
  st,e:=OpenStore(dir);mustOK(t,e);mustOK(t,st.CreateBucket("b"))
  originals:=map[string][]byte{}
  for i:=range lane.count{
   key:=fmt.Sprintf("body-%d",i)
   d:=genRandomBytes(int64(125710+i),lane.size)
   _,e=st.PutObject("b",key,d,"application/octet-stream",nil);mustOK(t,e)
   st.sealSegments()
   originals[key]=d
  }
  mustOK(t,st.Close())
  _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
  origin:=newDF22Remote(t);df22Init(t,dir,origin,"ma1257")
  st,e=OpenStore(dir);mustOK(t,e)
  opt:=DefaultRemoteOffloadOptions();opt.Apply=true
  opt.BundleBelow=0
  if lane.name=="bundle"{opt.BundleBelow=4<<20;opt.ignoreCohorts=true}
  r,e:=st.remoteOffload(opt);mustOK(t,e)
  if r.Packs!=lane.count||r.ObjectBytes!=r.VerifyBytes{t.Fatal("published scope or proof changed",r)}
  switch lane.name{
  case "single":if r.Bundles!=0||r.ObjectBytes>=remotePartBytes||r.Remote.Puts!=1{t.Fatal("single PUT not exercised",r)}
  case "bundle":if r.Bundles!=1||r.ObjectBytes>=remotePartBytes||r.Remote.Puts!=1{t.Fatal("small bundle control not exercised",r)}
  case "multipart":if r.Bundles!=0||r.ObjectBytes<=remotePartBytes||r.Remote.Puts<2{t.Fatal("multipart not exercised",r)}
  }
  h,signer:=newTestServerAndSignerFor(t,st)
  server:=httptest.NewServer(h)
  for k,want:=range originals{
   for _,lo:=range []int{31,len(want)/2,len(want)-4096}{
    resp:=doSignedRequest(t,server.Client(),server.URL,signer,"GET","/b/"+k,nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",lo,lo+4095)})
    got,e:=io.ReadAll(resp.Body);resp.Body.Close();mustOK(t,e)
    if resp.StatusCode!=206||!bytes.Equal(got,want[lo:lo+4096]){t.Fatal("signed range differs",lane.name,k,lo)}
   }
  }
  server.Close()
  rr,e:=st.remoteRecall(nil,true);mustOK(t,e)
  if rr.Packs!=r.Packs{t.Fatal("recall coverage changed",rr)}
  mustOK(t,st.Close());closeRemoteStore(dir)
  st,e=OpenStore(dir);mustOK(t,e);defer st.Close()
  df22ReadAll(t,st,originals)
  verify,e:=st.Verify(true);mustOK(t,e)
  if !verify.OK(){t.Fatal(verify.Issues)}
  t.Logf("lane=%s packs=%d bundles=%d wire_body=%d puts=%d exact_signed=%d",lane.name,r.Packs,r.Bundles,r.ObjectBytes,r.Remote.Puts,3*len(originals))
 })}
}
