package main

import (
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "testing"
 "time"
)

func TestMA4560WarmRejectedAhead(t *testing.T){
  warmBytes:=48*remotePageBytes
  later:=warmBytes+remoteGapBytes+remotePageBytes
  data:=make([]byte,later+8*remotePageBytes)
  for i:=range data{data[i]=byte(i*97+i/19+(i>>16))}
  actualCache,actualAdaptive,actualRead:=remoteCacheBytes,remoteAdaptive,remoteReadahead
  defer func(){remoteCacheBytes,remoteAdaptive,remoteReadahead=actualCache,actualAdaptive,actualRead}()
  remoteCacheBytes,remoteAdaptive,remoteReadahead=1<<20,false,false
  creds:=Credentials{AccessKeyID:"MA4560",SecretAccessKey:"loopback-authorized"}
  t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID",creds.AccessKeyID)
  t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY",creds.SecretAccessKey)
  dst,e:=OpenStore(t.TempDir())
  if e!=nil{t.Fatal(e)}
  defer dst.Close()
  if e=dst.CreateBucket("remote");e!=nil{t.Fatal(e)}
  srv:=httptest.NewServer(NewServer(dst,creds,"us-east-1"))
  defer srv.Close()
  cfg:=syncClientConfig{Endpoint:srv.URL,Bucket:"remote",Creds:creds,Region:"us-east-1",HTTPClient:srv.Client()}
  resp,raw,e:=cfg.signAndDo(t.Context(),http.MethodPut,"/remote/test4560/object",data,nil)
  if e!=nil||resp.StatusCode!=200{t.Fatal("signed fixture put",e,string(raw))}
  for _,shape:=range []string{"warm","one-hole","cold"}{
   t.Run(shape,func(t *testing.T){
    remote:=newRemoteStore(remoteConfig{Endpoint:srv.URL,Bucket:"remote",Region:"us-east-1",StoreID:"test4560"})
    defer remote.close()
    demand:=func(lo,hi int64){
     t.Helper()
     p:=make([]byte,hi-lo)
     if e:=remote.readAt("object",int64(len(data)),p,lo,true);e!=nil||!bytes.Equal(p,data[lo:hi]){
      t.Fatal("signed source or exact bytes",lo,hi,e)
     }
    }
    switch shape{
    case "warm": demand(0,warmBytes)
    case "one-hole":
     demand(0,17*remotePageBytes)
     demand(18*remotePageBytes,warmBytes)
    }
    before:=remote.snapshot()
    window:=4*remotePageBytes
    remote.prefetch("object",int64(len(data)),[][2]int64{{0,warmBytes},{later,later+window}})
    deadline:=time.Now().Add(3*time.Second)
    for remote.ahead.Load()!=0 {
     if time.Now().After(deadline){t.Fatal("readahead did not finish")}
     time.Sleep(time.Millisecond)
    }
    after:=remote.snapshot()
    advanced:=os.Getenv("MA4560_ALT")=="1"&&shape=="warm"
    want:=int64(0)
    if advanced{want=1}
    if after.Gets-before.Gets!=want {
     t.Fatal(fmt.Sprintf("unexpected disjoint request shape=%s before=%+v after=%+v",shape,before,after))
    }
    demand(later,later+window)
    post:=remote.snapshot()
    if post.Gets-before.Gets!=1||post.GetBytes-before.GetBytes!=window{t.Fatal("requested bytes differ",post,before)}
    t.Logf("MA4560 %s planned_gets=%d demand_gets=%d exact_bytes=%d",shape,after.Gets-before.Gets,post.Gets-after.Gets,post.GetBytes-before.GetBytes)
   })
  }
}
