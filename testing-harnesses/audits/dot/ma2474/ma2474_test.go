package main
import("bytes";"net/http";"net/http/httptest";"strings";"sync/atomic";"testing")
func TestMA2474UnchangedSignedPlanKeepsWire(t *testing.T){
 _,srcSrv,_,dstSrv,creds,region:=newReplicateTestServerPair(t)
 srcTS:=httptest.NewServer(srcSrv);defer srcTS.Close()
 var requests atomic.Int64
 dstTS:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.Contains(r.URL.Path,"negotiate")||r.URL.Path==zeros3SyncCommitPath||r.Method==http.MethodPut{requests.Add(1)}
  dstSrv.ServeHTTP(w,r)
 }))
 defer dstTS.Close()
 mustCreateReplicateBucket(t,dstSrv,"dst")
 for _,item:=range []struct{key string;b []byte}{
  {"empty.bin",nil},{"repeat.bin",bytes.Repeat(genRandomBytes(2474,512<<10),6)},
 }{
  mustPutSourceObject(t,srcSrv,"src",item.key,item.b,"application/octet-stream",nil)
  cfg:=replicateConfig{
   Source:syncClientConfig{Endpoint:srcTS.URL,Bucket:"src",Key:item.key,Creds:creds,Region:region,HTTPClient:srcTS.Client()},
   Dest:syncClientConfig{Endpoint:dstTS.URL,Bucket:"dst",Key:item.key,Creds:creds,Region:region,HTTPClient:dstTS.Client()},
  }
  _,err:=replicateObject(cfg);mustOK(t,err)
  n:=requests.Load()
  cfg.IfUnchanged=true
  p,err:=planReplication(cfg);mustOK(t,err)
  if !p.skip||p.action!=destActionEquivalent||len(p.plan.unique)!=0||p.wouldTransferBytes!=0||p.missingOccur!=0||len(p.plan.ordered)!=len(p.desc.Chunks){t.Fatal("skipped plan differs",item.key)}
  got,err:=replicateObject(cfg);mustOK(t,err)
  if got.Unchanged!=1||got.LogicalBytes!=int64(len(item.b))||got.BytesAvoided!=int64(len(item.b))||got.TotalChunks!=len(p.desc.Chunks)||got.ChunksReused!=got.TotalChunks||got.UploadedBytes!=0{
   t.Fatalf("changed public stats for %s: %+v",item.key,got)
  }
  if n!=requests.Load(){t.Fatal("unexpected no-op endpoint requests")}
  cfg.IfUnchanged=false
  p,err=planReplication(cfg);mustOK(t,err)
  if p.skip||p.missingOccur!=0||(len(item.b)>0&&len(p.plan.unique)==0){t.Fatal("invalid normal planning")}
 }
}
