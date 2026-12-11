package main

import (
 "bytes"
 "context"
 "net/http"
 "net/http/httptest"
 "net/http/httputil"
 "net/url"
 "strings"
 "sync/atomic"
 "testing"
)

func TestMA1545RemoteClientRootRefresh(t *testing.T) {
 endpoint:=newDF22Remote(t)
 dest,e:=url.Parse(endpoint.url);mustOK(t,e)
 var first,second atomic.Int64
 newProxy:=func(c *atomic.Int64)*httptest.Server{
  proxy:=httputil.NewSingleHostReverseProxy(dest)
  server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
   c.Add(1)
   proxy.ServeHTTP(w,r)
  }))
  t.Cleanup(server.Close)
  return server
 }
 p,q:=newProxy(&first),newProxy(&second)
 dir:=t.TempDir()
 cfg:=remoteConfig{Endpoint:p.URL,Bucket:endpoint.bucket,Prefix:"audit/initial/",Region:"us-east-1"}
 mustOK(t,RemoteInit(dir,cfg))
 a,e:=remoteStoreFor(dir);mustOK(t,e)
 ctx:=context.Background()
 payload:=b4Body(1545,131072)
 const key="packs/valid-namespace-audit"
 _,e=a.put(ctx,key,"",payload);mustOK(t,e)
 oldRoot:=a.keyRoot()
 if !strings.HasPrefix(oldRoot,"audit/initial/")||first.Load()==0||second.Load()!=0{t.Fatal("wrong initial remote namespace",oldRoot)}
 cfg.Endpoint=q.URL
 mustOK(t,RemoteInit(dir,cfg))
 b,e:=remoteStoreFor(dir);mustOK(t,e)
 if b==a||b.keyRoot()!=oldRoot||!strings.HasPrefix(b.objectURL(key,""),q.URL+"/"){t.Fatal("endpoint refresh did not replace cached URL")}
 for _,off:=range []int64{0,4192,1<<16,125881}{
  got:=make([]byte,4096)
  mustOK(t,b.getInto(ctx,key,int64(len(payload)),off,[][]byte{got},nil))
  if !bytes.Equal(got,payload[off:off+int64(len(got))]){t.Fatal("signed proxy response differs",off)}
 }
 if second.Load()!=4{t.Fatal("expected four GETs on the replacement endpoint",second.Load())}
 cfg.Prefix="audit/replacement/"
 mustOK(t,RemoteInit(dir,cfg))
 c,e:=remoteStoreFor(dir);mustOK(t,e)
 if c==b||c.keyRoot()==oldRoot||!strings.HasPrefix(c.keyRoot(),"audit/replacement/"){
  t.Fatal("namespace refresh did not replace cached prefix")
 }
 _,e=c.put(ctx,key,"",payload);mustOK(t,e)
 n,e:=c.head(ctx,key);mustOK(t,e)
 if n!=int64(len(payload)){t.Fatal("new location returned wrong size",n)}
 t.Logf("MA1545 exact signed=4 old_endpoint_requests=%d new_endpoint_requests=%d",first.Load(),second.Load())
}
