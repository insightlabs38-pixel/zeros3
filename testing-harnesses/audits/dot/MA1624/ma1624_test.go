package main
import("bytes";"fmt";"net/http";"net/http/httptest";"net/url";"runtime";"slices";"syscall";"testing";"time")
func ma1624CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func ma1624SmallCut(t *testing.T,seed int)[]byte{
 for n:=seed;n<seed+500;n++{
  b:=b4Body(n,cdcMaxChunkSize)
  cut:=findCDCBoundary(b)
  if cut>=cdcMinChunkSize&&cut<=24<<10{return bytes.Clone(b[:cut])}
 }
 t.Fatal("no bounded exact CDC fixture");return nil
}
func TestMA1624SignedSharedLeaves(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 const entries=2*journalPartPageRows+7
 const uploads=6
 source:=ma1624SmallCut(t,91919)
 shared:=bytes.Repeat(source,entries-1)
 for _,lane:=range []string{"changed-first","changed-last"}{
  dir:=t.TempDir();opts:=storeResearch{multipartPages:true}
  s,e:=openStoreWithFeatures(dir,true,false,false,false,false,opts);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
  srv,signer:=newTestServerAndSignerFor(t,s);ts:=httptest.NewServer(srv)
  var ids,keys,page []string
  var want [][]chunkRef
  seen:=map[string]bool{}
  for i:=range uploads{
   key:=fmt.Sprintf("obj-%d",i);id,e:=s.CreateMultipartUpload("b",key,"application/octet-stream",nil);mustOK(t,e)
   change:=ma1624SmallCut(t,94000+i*527)
   body:=make([]byte,0,len(shared)+len(change))
   if lane=="changed-first"{body=append(body,change...)}
   body=append(body,shared...)
   if lane=="changed-last"{body=append(body,change...)}
   fb10UploadPartHTTP(t,ts,signer,key,id,1,body,nil)
   p,e:=s.ListParts("b",key,id);mustOK(t,e)
   if len(p)!=1||len(p[0].chunks)!=entries||p[0].pages==""||seen[p[0].pages]{t.Fatal("distinct 3-leaf roster absent",lane,i,len(p[0].chunks))}
   if i>0 {
    a,b:=p[0].chunks,want[0]
    if lane=="changed-first"{a,b=a[1:],b[1:]}else{a,b=a[:entries-1],b[:entries-1]}
    if !slices.Equal(a,b){t.Fatal("prepared stable leaves are not identical",lane,i)}
   }
   seen[p[0].pages]=true
   keys,ids,page=append(keys,key),append(ids,id),append(page,p[0].pages)
   want=append(want,slices.Clone(p[0].chunks))
  }
  ts.Close();mustOK(t,s.Close())
  golden:=make([][]byte,uploads)
  for pair:=range 1{for range 1{
   var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0)
   st,cp:=time.Now(),ma1624CPU(t)
   s,e=openStoreWithFeatures(dir,true,false,false,false,false,opts);mustOK(t,e)
   w,c:=time.Since(st).Nanoseconds(),ma1624CPU(t)-cp;runtime.ReadMemStats(&m1)
   srv,signer:=newTestServerAndSignerFor(t,s)
   for i,key:=range keys{
    p,e:=s.ListParts("b",key,ids[i]);mustOK(t,e)
    if len(p)!=1||p[0].pages!=page[i]||!slices.Equal(p[0].chunks,want[i]){t.Fatal("page order or identity changed",lane,i)}
    uri,q:="/b/"+key,url.Values{"uploadId":{ids[i]}}.Encode()
    req:=httptest.NewRequest(http.MethodGet,uri+"?"+q,nil);signTestRequest(t,req,signer,uri,q,nil,time.Now(),nil)
    got:=httptest.NewRecorder();srv.ServeHTTP(got,req)
    if got.Code!=http.StatusOK{t.Fatal("signed list failed",lane,got.Code)}
    if golden[i]==nil{golden[i]=bytes.Clone(got.Body.Bytes())}else if !bytes.Equal(golden[i],got.Body.Bytes()){t.Fatal("signed XML changed",lane,i)}
   }
   t.Logf("MA1624 exact lane=%s pair=%d signed=%d roots=%d refs=%d alloc=%d nalloc=%d cpu_ns=%d wall_ns=%d",lane,pair,uploads,uploads,entries,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,c,w)
   mustOK(t,s.Close())
  }}
 }
}
