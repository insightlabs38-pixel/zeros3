package main

import (
 "bytes"
 "context"
 "fmt"
 "io"
 "net/http"
 "sync"
 "testing"
 "time"
)

type ma1558RT func(*http.Request)(*http.Response,error)
func (f ma1558RT) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}

func TestMA1558PendingPageSharing(t *testing.T){
 r:=newRemoteStore(remoteConfig{Endpoint:"http://unreachable.audit.invalid",Bucket:"audit",StoreID:"local-only",Region:"us-east-1"})
 r.creds=Credentials{AccessKeyID:"LocalPendingPageTest",SecretAccessKey:"LocalPendingPageTestSecret"}
 const size=16<<10
 data:=b4Body(1558,size)
 entered,again:=make(chan struct{}),make(chan struct{})
 var enter,allow sync.Once
 release:=func(){allow.Do(func(){close(again)})}
 defer release()
 r.http=&http.Client{Transport:ma1558RT(func(req *http.Request)(*http.Response,error){
  if req.Header.Get("Range")!="bytes=0-16383"||req.Header.Get("Authorization")==""{
   return nil,fmt.Errorf("unexpected range/signature: %s",req.Header.Get("Range"))
  }
  enter.Do(func(){close(entered)})
  select{case <-again:case <-req.Context().Done():return nil,req.Context().Err()}
  return &http.Response{Request:req,StatusCode:http.StatusPartialContent,ContentLength:size,Header:http.Header{
   "Content-Range":[]string{"bytes 0-16383/16384"},
  },Body:io.NopCloser(bytes.NewReader(data))},nil
 })}
 errs:=make(chan error,8)
 read:=func(i int){
  out:=make([]byte,4096)
  at:=int64(i*111)
  e:=r.readAtCtx(context.Background(),"packs/valid-pending-audit",size,out,at,true)
  if e==nil&&!bytes.Equal(out,data[at:at+4096]){e=fmt.Errorf("inexact demand %d",i)}
  errs<-e
 }
 go read(0)
 select{case <-entered:case <-time.After(5*time.Second):t.Fatal("owner never started")}
 for i:=1;i<8;i++{go read(i)}
 deadline:=time.Now().Add(5*time.Second)
 for r.snapshot().Waits<7&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
 release()
 for range 8 {mustOK(t,<-errs)}
 stats:=r.snapshot()
 if stats.Waits!=7||stats.PageMisses!=1||stats.Gets!=1||stats.GetBytes!=size {
  t.Fatal("pending page ownership changed",stats)
 }
 t.Logf("MA1558 exact requests=8 misses=1 waits=7 gets=1")
}
