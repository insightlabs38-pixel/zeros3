package main
import("bytes";"crypto/sha256";"fmt";"io";"net/http/httptest";"os";"slices";"testing")
func TestMA1195VerifyWorkspace(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,n:=range []int{32,256,16}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   src:=t.TempDir();s,e:=OpenStore(src);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   payload:=func(i int)[]byte{
    if n!=16{return genRandomBytes(int64(117800+i),(24<<20)/n)}
    var out bytes.Buffer
    for out.Len()<768<<10{fmt.Fprintf(&out,"fixture=%d cursor=%d maintenance repeated file line content %s\n",i,out.Len(),"q")}
    return out.Bytes()[:768<<10]
   }
   for i:=0;i<n;i++{
    _,e=s.PutObject("b",fmt.Sprintf("item-%02d",i),payload(i),"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
   }
   if n==16{
    rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    rep,e:=s.repack(rr,repackOptions{TargetBytes:768<<10,MaxLivePercent:100,Compress:true,Recompress:true});mustOK(t,e)
    if rep.CompressedRecords==0{t.Fatal("compression control not exercised",rep)}
   }
   mustOK(t,s.Close())
   p,e:=tierMove(src,tierMoveOptions{From:tierHot,To:tierWarm,All:true});mustOK(t,e)
   if len(p.Packs)<n&&n!=16{t.Fatal("native move scope too small",len(p.Packs),n)}
   ids:=[]string{};for _,v:=range p.Packs{ids=append(ids,v.ID)}
   for pass:=0;pass<2;pass++{
    {
     dst:=t.TempDir();mustOK(t,os.CopyFS(dst,os.DirFS(src)))
     r,e:=tierMove(dst,tierMoveOptions{From:tierHot,To:tierWarm,All:true,Apply:true})
     mustOK(t,e)
     if !slices.Equal(r.Packs,p.Packs)||r.PacksMoved!=len(ids){t.Fatal("applied plan changed",r,p)}
     retry,e:=tierMove(dst,tierMoveOptions{From:tierHot,To:tierWarm,IDs:slices.Clone(ids),Apply:true});mustOK(t,e)
     if retry.PacksMoved!=0||len(retry.Packs)!=len(ids){t.Fatal("existing destination retry changed",retry)}
     for _,it:=range retry.Packs{if it.Action!="already-moved"{t.Fatal(it)}}
     s,e=OpenStore(dst);mustOK(t,e)
     v,e:=s.Verify(true);mustOK(t,e);if !v.OK(){t.Fatal(v.Issues)}
     h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
     for _,i:=range []int{0,n/2,n-1}{
      r:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET",fmt.Sprintf("/b/item-%02d",i),nil,map[string]string{"Range":"bytes=4089-8184"})
      got,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e)
      if r.StatusCode!=206||!bytes.Equal(got,payload(i)[4089:8185]){t.Fatal("signed content changed",i)}
     }
     srv.Close();mustOK(t,s.Close());mustOK(t,os.RemoveAll(dst))
     t.Logf("input=%d packs=%d repeat=%d moved=%d signed=3",n,len(ids),pass,r.BytesMoved)
    }
   }
  })
 }
}

func TestMA1195WorkspaceBoundary(t *testing.T){
 dir:=t.TempDir()
 small,smallRows:=df62Pack(t,dir,256,1024)
 big,bigRows:=df62Pack(t,dir,12,256<<10)
 w:=new(moveVerifyWorkspace)
 for i,path:=range []string{small,big,small,big,small}{
  want:=smallRows;if i%2==1{want=bigRows}
  info,got,e:=verifyPackFileSeedWork(path,nil,nil,false,w);mustOK(t,e)
  if info.records!=len(want)||!slices.Equal(want,got){t.Fatal("alternating native proof changed")}
  n:=0
  _,_,e=verifyPackFileSeedWork(path,func(row packEntry,plain,wire []byte)bool{
   if sha256.Sum256(plain)!=row.sha||int(row.stored)!=len(wire){t.Fatal("record callback changed")}
   n++;return n<7
  },nil,false,w)
  if e!=errPackNeedsRewrite||n!=7{t.Fatal("proof callback termination changed",n,e)}
  if bytes:=cap(w.payload)+cap(w.decoded)+w.reader.Size();bytes>1536<<10{t.Fatal("retained too much proof work",bytes)}
 }
}
