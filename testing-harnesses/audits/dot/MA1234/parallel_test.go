package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/xml"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "os"
 "runtime"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

type ma1234At struct{ io.ReaderAt; n atomic.Int64 }
func (a *ma1234At) ReadAt(p []byte, off int64) (int,error) {
 n,e:=a.ReaderAt.ReadAt(p,off); a.n.Add(int64(n)); return n,e
}
type ma1234Transport struct { base http.RoundTripper; parts,payload,live,peak atomic.Int64 }
func (t *ma1234Transport) RoundTrip(r *http.Request)(*http.Response,error) {
 if r.Method==http.MethodPut && r.URL.Query().Has("partNumber") {
  t.parts.Add(1)
  t.payload.Add(r.ContentLength)
  n:=t.live.Add(1)
  for old:=t.peak.Load(); n>old; old=t.peak.Load() {if t.peak.CompareAndSwap(old,n){break}}
  defer t.live.Add(-1)
 }
 return t.base.RoundTrip(r)
}
type ma1234Part struct { number int; off,n int64; digest string }
func ma1234Parallel(ctx context.Context,rs *remoteStore,k string,v *ma1232View,parts []ma1234Part) error {
 var start struct{ UploadID string `xml:"UploadId"` }
 if e:=rs.post(ctx,k,"uploads",nil,&start);e!=nil{return e}
 if start.UploadID==""{return errors.New("origin missing upload id")}
 id:=url.QueryEscape(start.UploadID)
 pending:=true
 defer func(){ if pending{cleanup,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel(); _=rs.del(cleanup,k,"uploadId="+id)} }()
 tags:=make([]ma1232Part,len(parts))
 errs:=make([]error,len(parts))
 var wg sync.WaitGroup
 slots:=make(chan struct{},remoteUploadParts)
 for i,p:=range parts {
  slots<-struct{}{}
  wg.Go(func(){
   defer func(){<-slots}()
   target:=rs.objectURL(k,fmt.Sprintf("partNumber=%d&uploadId=%s",p.number,id))
   endpoint,e:=url.Parse(target)
   if e!=nil{errs[i]=e;return}
   if endpoint.Hostname()!="127.0.0.1" && endpoint.Hostname()!="::1"{errs[i]=errors.New("expected loopback");return}
   body:=&ma1232Body{Reader:io.NewSectionReader(v,p.off,p.n),done:make(chan struct{})}
   req,e:=http.NewRequestWithContext(ctx,http.MethodPut,target,body)
   if e!=nil{body.Close();errs[i]=e;return}
   req.ContentLength=p.n
   if e=signSigV4Request(req,rs.creds,rs.cfg.Region,p.digest,time.Now());e!=nil{body.Close();errs[i]=e;return}
   resp,e:=rs.http.Do(req)
   if resp!=nil{_,_=io.Copy(io.Discard,resp.Body);if ce:=resp.Body.Close();e==nil{e=ce}}
   select{case <-body.done:case <-ctx.Done():errs[i]=ctx.Err();return}
   if e!=nil{errs[i]=e;return}
   if resp==nil || resp.StatusCode!=http.StatusOK || resp.Header.Get("Etag")==""{errs[i]=errors.New("part not accepted");return}
   tags[i]=ma1232Part{p.number,resp.Header.Get("Etag")}
  })
 }
 wg.Wait()
 if e:=errors.Join(errs...);e!=nil{return e}
 payload,e:=xml.Marshal(struct{XMLName xml.Name `xml:"CompleteMultipartUpload"`;Parts []ma1232Part `xml:"Part"`}{Parts:tags});if e!=nil{return e}
 var done struct{Key string `xml:"Key"`}
 if e=rs.post(ctx,k,"uploadId="+id,payload,&done);e!=nil{return e}
 pending=false
 return nil
}
func TestMA1234Parallel(t *testing.T){
 paths:=[]string{"../../lr430/inputs/curl-8.14.1.tar.gz","../../lr442/inputs/pingora-0.6.0.tar.gz","../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz"}
 for pair:=range 3 {
  for arm:=range 2 {
   mode:=(pair+arm)%2
   t.Run(fmt.Sprintf("%d/%d",pair,mode),func(t *testing.T){
    backend:=newDF22Remote(t)
    root:=t.TempDir()
    df22Init(t,root,backend,"ma1234")
    rs,e:=remoteStoreFor(root);mustOK(t,e);defer closeRemoteStore(root)
    base:=rs.http.Transport
    if base==nil{base=http.DefaultTransport}
    tracker:=&ma1234Transport{base:base}
    client:=*rs.http
    client.Transport=tracker
    client.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
    original:=rs.http;rs.http=&client
    defer func(){rs.http=original}()
    ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
    var payload ma1232View
    var fs []*ma1234At
    var sizes []int64
    for _,path:=range paths {
     f,e:=os.Open(path);mustOK(t,e);defer f.Close()
     st,e:=f.Stat();mustOK(t,e)
     fs,sizes=append(fs,&ma1234At{ReaderAt:f}),append(sizes,st.Size())
    }
    for r:=range 9 { for i:=range paths {j:=(r+i)%len(paths);payload.add(fs[j],sizes[j])} }
    tr:=[]byte(strings.Repeat("proof-trailer",17)); trailer:=&ma1234At{ReaderAt:bytes.NewReader(tr)}
    payload.add(trailer,int64(len(tr)))
    fs=append(fs,trailer)
    readBytes:=func()int64{n:=int64(0);for _,f:=range fs{n+=f.n.Load()};return n}
    if payload.size<=remotePartBytes*int64(remoteUploadParts){t.Fatal("multipart waves not exercised")}
    h:=sha256.New()
    var a,b runtime.MemStats
    runtime.GC();runtime.ReadMemStats(&a);start:=time.Now()
    var parts []ma1234Part
    if mode==0{
     n,e:=io.Copy(h,io.NewSectionReader(&payload,0,payload.size));mustOK(t,e)
     if n!=payload.size{t.Fatal("whole source pre-hash incomplete")}
    }else{
     scratch:=make([]byte,64<<10);q:=sha256.New()
     for off:=int64(0);off<payload.size;off+=remotePartBytes{
      n:=min(remotePartBytes,payload.size-off); q.Reset()
      nn,e:=io.CopyBuffer(io.MultiWriter(h,q),io.NewSectionReader(&payload,off,n),scratch);mustOK(t,e)
      if nn!=n{t.Fatal("part pre-hash incomplete")}
      parts=append(parts,ma1234Part{len(parts)+1,off,n,hex.EncodeToString(q.Sum(nil))})
     }
    }
    prehash:=time.Since(start)
    if mode==0{mustOK(t,rs.upload(ctx,"replay",io.NewSectionReader(&payload,0,payload.size),payload.size))}else{mustOK(t,ma1234Parallel(ctx,rs,"replay",&payload,parts))}
    wall:=time.Since(start);runtime.ReadMemStats(&b)
    n,e:=rs.head(ctx,"replay");mustOK(t,e)
    if n!=payload.size{t.Fatal("origin HEAD differs",n,payload.size)}
    verify:=sha256.New()
    mustOK(t,rs.stream(ctx,"replay",payload.size,func()io.Writer{return verify}))
    if !bytes.Equal(h.Sum(nil),verify.Sum(nil)){t.Fatal("readback SHA differs")}
    expectedParts:=(payload.size+remotePartBytes-1)/remotePartBytes
    if tracker.parts.Load()!=expectedParts || tracker.payload.Load()!=payload.size || readBytes()!=2*payload.size{t.Fatal("positive-path attribution mismatch",tracker.parts.Load(),tracker.payload.Load(),readBytes())}
    if tracker.peak.Load()<2 || tracker.peak.Load()>int64(remoteUploadParts){t.Fatal("expected overlapping but bounded requests",tracker.peak.Load())}
    t.Logf("pair=%d mode=%d body=%d digest=%x source_reads=%d parts=%d declared_bytes=%d max_roundtrips=%d alloc=%d prehash_ns=%d through_complete_ns=%d",
       pair,mode,payload.size,h.Sum(nil),readBytes(),tracker.parts.Load(),tracker.payload.Load(),tracker.peak.Load(),b.TotalAlloc-a.TotalAlloc,prehash.Nanoseconds(),wall.Nanoseconds())
   })
  }
 }
}
