package main
import("archive/tar";"bytes";"compress/gzip";"encoding/json";"fmt";"io";"net/http/httptest";"os";"testing")
func ma1177Source(t *testing.T,family string)[][]byte{
 f,e:=os.Open("../../lr430/inputs/"+family+".tar.gz");mustOK(t,e);defer f.Close()
 gz,e:=gzip.NewReader(f);mustOK(t,e);defer gz.Close()
 tr:=tar.NewReader(gz)
 var out [][]byte
 for {
  h,e:=tr.Next();if e==io.EOF{break};mustOK(t,e)
  if h.Typeflag!=tar.TypeReg||h.Size<800||h.Size>12<<10{continue}
  b,e:=io.ReadAll(tr);mustOK(t,e);out=append(out,b)
  if len(out)==1024{break}
 }
 if len(out)<96{t.Fatal("source population too small",len(out))}
 return out
}
func TestMA1180TierStatus(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,f:=range []string{"curl-8.14.1","nginx-1.28.0"}{
  t.Run(f,func(t *testing.T){
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   objs:=ma1177Source(t,f)
   for i,b:=range objs{
    _,e=s.PutObject("b",fmt.Sprintf("item-%04d",i),b,"application/octet-stream",nil);mustOK(t,e)
    if i%32==31{s.sealSegments()}
   }
   s.sealSegments()
   for i:=range 4{
    st:=s.packSnap();var id string
    for _,p:=range st.packs{if p.tier==tierHot&&!p.open&&p.id!=""{id=p.id;break}}
    if id==""{t.Fatal("missing hot pack to move",i)}
    mustOK(t,s.movePack(id,tierHot,tierWarm));mustOK(t,s.reloadPacks())
   }
   prior:=smallObjectSegments
   smallObjectSegments=false
   for i:=range 32{
    _,e=s.PutObject("b",fmt.Sprintf("loose-%04d",i),genRandomBytes(int64(117700+i),2<<10),"application/octet-stream",nil)
    if e!=nil{smallObjectSegments=prior;t.Fatal(e)}
   }
   smallObjectSegments=prior
   mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   rr,e:=s.computeReachability(false);mustOK(t,e)
   baseline,e:=s.ma1180LegacyTierStatus(rr);mustOK(t,e)
   if baseline.LooseChunks==0||baseline.Tiers[1].PackCount==0{t.Fatal("missing mixed physical inputs",baseline)}
   want,e:=json.Marshal(baseline);mustOK(t,e)
   var human bytes.Buffer;printTierStatusHuman(&human,baseline)
   check:=func(r reachabilityResult){
    got,e:=s.tierStatus(r);mustOK(t,e);b,e:=json.Marshal(got);mustOK(t,e)
    if !bytes.Equal(want,b){t.Fatalf("status JSON changed\n%s\n%s",want,b)}
    var text bytes.Buffer;printTierStatusHuman(&text,got)
    if !bytes.Equal(text.Bytes(),human.Bytes()){t.Fatal("human status changed")}
   }
   check(rr)
   legacy:=rr;legacy.tbl=nil;legacy.manTbl=nil;legacy.graphLive=nil
   check(legacy)
   binary,e:=s.reachabilityScan(false,nil);mustOK(t,e)
   if len(binary.ReferencedChunks)!=0{t.Fatal("binary control unexpectedly materialized hex keys")}
   check(binary)
   t.Logf("status equivalent family=%s loose=%d warm=%d representations=3",f,baseline.LooseChunks,baseline.Tiers[1].PackCount)
   h,signer:=newTestServerAndSignerFor(t,s);server:=httptest.NewServer(h);defer server.Close()
   for _,i:=range []int{0,len(objs)/2,len(objs)-1}{
    r:=doSignedRequest(t,server.Client(),server.URL,signer,"GET",fmt.Sprintf("/b/item-%04d",i),nil,nil)
    b,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e)
    if r.StatusCode!=200||!bytes.Equal(b,objs[i]){t.Fatal("signed input changed",i)}
   }
   v,e:=s.Verify(true);mustOK(t,e);if !v.OK(){t.Fatal(v.Issues)}
  })
 }
}
