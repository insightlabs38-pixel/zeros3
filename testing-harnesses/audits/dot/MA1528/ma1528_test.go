package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/xml"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "runtime"
 "strconv"
 "sync"
 "testing"
 "time"
)

func TestMA1528UploadRoundTripTradeoff(t *testing.T) {
 old:=remotePartBytes
 t.Cleanup(func(){remotePartBytes=old})
 root:=os.Getenv("MA1528_WORKSPACE")
 a,e:=os.ReadFile(filepath.Join(root,"ma1510/corpus/git-2.51.3.tar.xz"));mustOK(t,e)
 b,e:=os.ReadFile(filepath.Join(root,"ma1510/corpus/ffmpeg-7.1.6.tar.xz"));mustOK(t,e)
 for _,v:=range []struct{name string; count,wantRetry int; delay time.Duration}{
  {"low-rtt",7,0,time.Millisecond},
  {"high-rtt",7,0,100*time.Millisecond},
  {"high-rtt-retry",7,1,100*time.Millisecond},
 } {
  t.Run(v.name,func(t *testing.T){
   var seq [][]byte
   for i:=range v.count {if i%2==0{seq=append(seq,a)}else{seq=append(seq,b)}}
   makeSource:=func()io.Reader{list:=make([]io.Reader,len(seq));for i,p:=range seq{list[i]=bytes.NewReader(p)};return io.MultiReader(list...)}
   total:=int64(0)
   for _,p:=range seq{total+=int64(len(p))}
   all:=sha256.New();_,e:=io.Copy(all,makeSource());mustOK(t,e)
   wantFull:=hex.EncodeToString(all.Sum(nil))
   for pair:=range 3{for j:=range 2 {
    arm:=(pair+j)%2
    remotePartBytes=16<<20;if arm==1 {remotePartBytes=64<<20}
    expected:=make([]string,(total+remotePartBytes-1)/remotePartBytes)
    original:=makeSource()
    for i:=range expected {
     h:=sha256.New()
     _,err:=io.CopyN(h,original,min(remotePartBytes,total-int64(i)*remotePartBytes));mustOK(t,err)
     expected[i]=hex.EncodeToString(h.Sum(nil))
    }
    var mu sync.Mutex
    counts:=make([]int,len(expected))
    completed:=false
    var sent int64
    reqErr:=""
    reject:=func(w http.ResponseWriter,s string){mu.Lock();if reqErr==""{reqErr=s};mu.Unlock();http.Error(w,s,400)}
    server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
     if r.Header.Get("Authorization")=="" {reject(w,"missing request signature");return}
     q:=r.URL.Query()
     // Delay each actual response without pretending to shape its body bandwidth.
     time.Sleep(v.delay)
     if arm==1 {
      if r.Method!="PUT"||len(q)!=0{reject(w,"single PUT path");return}
      h:=sha256.New()
      n,err:=io.Copy(h,r.Body)
      got:=hex.EncodeToString(h.Sum(nil))
      if err!=nil||n!=total||got!=wantFull||got!=r.Header.Get("X-Amz-Content-Sha256"){
       reject(w,"single PUT payload differs");return
      }
      mu.Lock();sent+=n;counts[0]++;first:=counts[0]==1;mu.Unlock()
      if first&&v.wantRetry!=0 {http.Error(w,"simulated provider throttle",429);return}
      mu.Lock();completed=true;mu.Unlock()
      w.Header().Set("ETag","single");return
     }
     if r.Method=="POST"&&q.Has("uploads"){fmt.Fprint(w,"<InitiateMultipartUploadResult><UploadId>audit-bounded</UploadId></InitiateMultipartUploadResult>");return}
     if q.Get("uploadId")!="audit-bounded"{reject(w,"wrong upload id");return}
     switch r.Method {
     case "PUT":
      number,_:=strconv.Atoi(q.Get("partNumber"))
      if number<1||number>len(expected){reject(w,"wrong part number");return}
      h:=sha256.New()
      n,err:=io.Copy(h,r.Body)
      got:=hex.EncodeToString(h.Sum(nil))
      if err!=nil||n!=min(remotePartBytes,total-int64(number-1)*remotePartBytes)||got!=expected[number-1]||got!=r.Header.Get("X-Amz-Content-Sha256"){
       reject(w,"part data or signed digest differs");return
      }
      mu.Lock();sent+=n;counts[number-1]++;first:=counts[number-1]==1;mu.Unlock()
      if first&&number==2&&v.wantRetry!=0{http.Error(w,"retry for measurement",429);return}
      w.Header().Set("ETag",fmt.Sprintf("\"part-%d\"",number))
     case "POST":
      var done struct {Parts []struct{ Number int `xml:"PartNumber"`; ETag string } `xml:"Part"`}
      if xml.NewDecoder(r.Body).Decode(&done)!=nil||len(done.Parts)!=len(expected){reject(w,"completion length");return}
      for i,p:=range done.Parts{if p.Number!=i+1||p.ETag!=fmt.Sprintf("\"part-%d\"",i+1){reject(w,"completion identity");return}}
      mu.Lock();completed=true;mu.Unlock()
      fmt.Fprint(w,"<CompleteMultipartUploadResult><Key>packs/audit</Key></CompleteMultipartUploadResult>")
     default:
      reject(w,"unexpected request")
     }
    }))
    rs:=newRemoteStore(remoteConfig{Endpoint:server.URL,Bucket:"bench",Prefix:"ma1528",StoreID:"bounded-multipart",Region:"us-east-1"})
    rs.creds=Credentials{AccessKeyID:"TestAccessKeyForAudit",SecretAccessKey:"TestSecretKeyOnlyForInProcessBenchmark"}
    var before,after runtime.MemStats
    runtime.GC();runtime.ReadMemStats(&before);st:=time.Now()
    e:=rs.upload(context.Background(),"packs/audit",makeSource(),total)
    wall:=time.Since(st)
    runtime.ReadMemStats(&after)
    rs.close();server.Close()
    mustOK(t,e)
    mu.Lock()
    if reqErr!=""||!completed{t.Fatal(reqErr,completed)}
    for i,n:=range counts{want:=1;if i==1&&arm==0||i==0&&arm==1{want+=v.wantRetry};if n!=want{t.Fatal("part count",i,n,want)}}
    mu.Unlock()
    t.Logf("MA1528 exact fixture=%s pair=%d arm=%d logical=%d parts=%d retries=%d heap_bytes=%d wall_ns=%d wire_upload_bytes=%d",v.name,pair,arm,total,len(expected),rs.stats.Retries.Load(),after.TotalAlloc-before.TotalAlloc,wall.Nanoseconds(),sent)
   }}
  })
 }
}
