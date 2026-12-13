package main

import(
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "os"
 "path/filepath"
 "sync"
 "testing"
 "time"
)
func TestMA2536OptInSignedRoutes(t *testing.T){
 for _,name:=range []string{"curl-8.24.0","cmake-4.3.6"}{
  t.Run(name,func(t *testing.T){
   rawArchive,e:=os.ReadFile(filepath.Join(os.Getenv("MA2536_CORPUS"),name+".tar.gz"));mustOK(t,e)
   p:=newDF86Peer(t,"b")
   rows:=make([]nativeBatchObject,0,24)
   for i:=range 24{
    key:=fmt.Sprintf("archives/%03d",i)
    _,e:=p.srv.store.PutObject("b",key,rawArchive,"application/octet-stream",nil);mustOK(t,e)
    rows=append(rows,nativeBatchObject{Bucket:"b",Key:key})
   }
   cfg:=p.cfg()
   body:=func(items []nativeBatchObject)[]byte{
    b,e:=json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version:nativeBatchVersion,Items:items});mustOK(t,e)
    return b
   }
   all,small:=body(rows),body(rows[:1])
   run:=func(c syncClientConfig,request []byte,opt bool,limit int64)(*http.Response,[]byte,error){
    headers:=map[string]string{"Content-Type":"application/json"}
    if opt{headers["X-ZeroS3-Describe-Encoding"]="gzip"}
    return c.signAndDoLimit(context.Background(),http.MethodPost,nativeBatchDescribe,request,headers,limit)
   }
   r,plain,e:=run(cfg,all,false,maxNativeBatchBytes);mustOK(t,e)
   if r.StatusCode!=200||r.Uncompressed||len(plain)<128<<10{t.Fatal("not a wide plain control")}
   r,out,e:=run(cfg,all,true,maxNativeBatchBytes);mustOK(t,e)
   if r.StatusCode!=200||!r.Uncompressed||!bytes.Equal(out,plain){t.Fatal("opted-in decoded response differs")}
   if _,_,e=run(cfg,all,true,int64(len(plain)-1));!errors.Is(e,errPeerResponseTooLarge){t.Fatalf("decoded limit changed: %v",e)}
   transport:=http.DefaultTransport.(*http.Transport).Clone();defer transport.CloseIdleConnections()
   transport.DisableCompression=true;c:=cfg;c.HTTPClient=&http.Client{Transport:transport,Timeout:15*time.Second}
   r,out,e=run(c,all,true,maxNativeBatchBytes);mustOK(t,e)
   if r.Uncompressed||r.Header.Get("Content-Encoding")!=""||!bytes.Equal(plain,out){t.Fatal("client without gzip did not receive plain JSON")}
   r,out,e=run(cfg,small,true,maxNativeBatchBytes);mustOK(t,e)
   if r.Uncompressed||len(out)>=128<<10{t.Fatal("small control was unnecessarily compressed")}
   var g sync.WaitGroup
   for range 12{
    g.Add(1);go func(){defer g.Done()
     res,got,e:=run(cfg,all,true,maxNativeBatchBytes)
     if e!=nil||!res.Uncompressed||!bytes.Equal(got,plain){t.Errorf("concurrent gzip decode mismatch: %v",e)}
    }()
   }
   g.Wait()
   t.Logf("MA2536 archive=%s verified_plain=%d concurrent=12 decoded_limit_kept=true",name,len(plain))
  })
 }
}
