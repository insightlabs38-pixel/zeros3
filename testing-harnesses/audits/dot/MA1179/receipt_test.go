package main
import("bytes";"fmt";"io";"net/http/httptest";"slices";"testing")
func TestMA1179GuardedTierPlan(t *testing.T){
 g1CDCSpecific(t,"layout")
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 const count=1050
 payload:=func(i int)[]byte{return genRandomBytes(int64(117900+i),20<<10)}
 for i:=0;i<count;i++{
  _,e=s.PutObject("b",fmt.Sprintf("key-%04d",i),payload(i),"application/octet-stream",nil);mustOK(t,e)
  s.sealSegments()
 }
 mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
 st:=s.packSnap()
 if len(st.packs)<1024{t.Fatal("native guard not reached",len(st.packs))}
 p,e:=s.planTierMove(tierMoveOptions{From:tierHot,To:tierWarm,All:true});mustOK(t,e)
 if len(p)<256{t.Fatal("native request guard not reached",len(p))}
 ids:=make([]string,0,len(p)+2)
 for j:=len(p)-1;j>=0;j--{ids=append(ids,p[j].ID);if j%5==0{ids=append(ids,p[j].ID)}}
 control,e:=s.planTierMove(tierMoveOptions{From:tierHot,To:tierWarm,IDs:slices.Clone(ids)});mustOK(t,e)
 if !slices.Equal(p,control){t.Fatal("all batch and linear explicit results differ")}
 absent:=fmt.Sprintf("%064x",1179)
 if _,e=s.planTierMove(tierMoveOptions{From:tierHot,To:tierWarm,IDs:[]string{absent}});e==nil{t.Fatal("missing pack did not fail")}
 if _,e=s.planTierMove(tierMoveOptions{From:tierHot,To:tierWarm,IDs:[]string{"bad-id"}});e==nil{t.Fatal("invalid pack did not fail")}
 h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h);defer srv.Close()
 for _,i:=range []int{0,29,255,512,1023,1049}{
  r:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET",fmt.Sprintf("/b/key-%04d",i),nil,map[string]string{"Range":"bytes=4094-8189"})
  b,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e)
  if r.StatusCode!=206||!bytes.Equal(b,payload(i)[4094:8190]){t.Fatal("signed replay changed",i)}
 }
 verify,e:=s.Verify(true);mustOK(t,e);if !verify.OK(){t.Fatal(verify.Issues)}
 t.Logf("catalog=%d plans=%d signed=6",len(st.packs),len(p))
}
