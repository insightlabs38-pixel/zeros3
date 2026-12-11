package main
import("bytes";"compress/gzip";"crypto/sha256";"fmt";"io";"net/http";"net/http/httptest";"os";"path/filepath";"sync/atomic";"testing";"time")
func TestMA1606WorkspaceSourceModes(t *testing.T){
 root:=os.Getenv("MA1606_WORKSPACE")
 f,e:=os.Open(filepath.Join(root,"lr430/inputs","curl-8.14.1.tar.gz"));mustOK(t,e)
 gz,e:=gzip.NewReader(f);mustOK(t,e)
 body,e:=io.ReadAll(io.LimitReader(gz,12<<20));mustOK(t,e);mustOK(t,gz.Close());mustOK(t,f.Close())
 if len(body)!=12<<20{t.Fatal("short source")}
 parts:=[][]byte{body[:5<<20],body[5<<20:10<<20],body[10<<20:]}
 sha:=fmt.Sprintf("%x",sha256.Sum256(body))
 oldMin:=directPackMinBytes
 defer func(){directPackMinBytes=oldMin}()
 for _,name:=range []string{"loose","warm-deflate","remote-cold"}{
  t.Run(name,func(t *testing.T){
   if name=="loose"{directPackMinBytes=1<<60}else{directPackMinBytes=oldMin}
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   var remote *remoteStore
   var counts atomic.Int64
   if name!="loose"{
    for i,b:=range parts{_,e=s.PutObject("b",fmt.Sprintf("source-%d",i),b,"application/octet-stream",nil);mustOK(t,e)}
    mustOK(t,s.Close())
    tierTo,tierName:=tierWarm,"warm";if name=="remote-cold"{tierTo,tierName=tierCold,"cold"}
    _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierTo,All:true,Apply:true});mustOK(t,e)
    b5Repack(t,dir,repackOptions{Tier:tierName})
    if name=="remote-cold"{
     origin:=newDF22Remote(t);s=df23Offload(t,dir,origin,"")
     remote,e=remoteStoreFor(dir);mustOK(t,e)
    }else{s,e=OpenStore(dir);mustOK(t,e)}
   }
   defer s.Close()
   s.packTrace=&packTrace{OnRecord:func(_ *[32]byte,_ int32,_ int64,_ uint32,_ uint32,codec byte,_,_ int64){
    if codec==packCodecDeflate||codec==packCodecPreset||isBlockedCodec(codec){counts.Add(1)}
   }}
   srv,signer:=newTestServerAndSignerFor(t,s)
   ts:=httptest.NewServer(srv);defer ts.Close()
   id,e:=s.CreateMultipartUpload("b","completed","application/octet-stream",nil);mustOK(t,e)
   var requested []completedPart
   for i,b:=range parts{requested=append(requested,completedPart{i+1,fb10UploadPartHTTP(t,ts,signer,"completed",id,i+1,b,nil)})}
   var payload atomic.Int64
   old:=testHook;testHook=func(p string){if p==hookMultipartSourcePayload{payload.Add(1)}}
   before:=counts.Load()
   var rb int64
   if remote!=nil{closeRemoteStore(dir);remote,e=remoteStoreFor(dir);mustOK(t,e);rb=remote.stats.GetBytes.Load()}
   _,m,e:=s.CompleteMultipartUpload("b","completed",id,requested)
   testHook=old;mustOK(t,e)
   decoded:=counts.Load()-before
   if m.ObjectSHA256!=sha||m.TotalLength!=int64(len(body))||payload.Load()==0 {t.Fatal("completion incorrect",name)}
   if name=="warm-deflate"&&decoded<16{t.Fatal("warm decoder path absent",decoded)}
   if name=="loose"&&decoded!=0{t.Fatal("loose lane hit decoder",decoded)}
   var remoteBytes int64
   if remote!=nil{
    remoteBytes=remote.stats.GetBytes.Load()-rb
    if decoded<16||remoteBytes==0{t.Fatal("cold decoding or backfill absent",decoded,remoteBytes)}
   }
   uri:="/b/completed"
   for _,lo:=range []int{(5<<20)-91,(10<<20)-92}{
    q:=httptest.NewRequest(http.MethodGet,uri,nil)
    q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,lo+4095));signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
    got:=httptest.NewRecorder();srv.ServeHTTP(got,q)
    if got.Code!=http.StatusPartialContent||!bytes.Equal(got.Body.Bytes(),body[lo:lo+4096]){t.Fatal("signed replay mismatch",name)}
   }
   t.Logf("MA1606 exact source=%s signed=2 read_chunks=%d decoded=%d backing_bytes=%d",name,payload.Load(),decoded,remoteBytes)
  })
 }
}
