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

func TestMA1525BoundedMultipartBuffers(t *testing.T) {
 old:=remotePartBytes
 remotePartBytes=5<<20
 t.Cleanup(func(){remotePartBytes=old;ma1525BufferReuse=false})
 root:=os.Getenv("MA1525_WORKSPACE")
 a,e:=os.ReadFile(filepath.Join(root,"ma1510/corpus/git-2.51.3.tar.xz"));mustOK(t,e)
 b,e:=os.ReadFile(filepath.Join(root,"ma1510/corpus/ffmpeg-7.1.6.tar.xz"));mustOK(t,e)
 for _,v:=range []struct{name string; count,wantRetry int}{
  {"small",2,0},
  {"many",7,1},
 } {
  t.Run(v.name,func(t *testing.T){
   var seq [][]byte
   for i:=range v.count {if i%2==0{seq=append(seq,a)}else{seq=append(seq,b)}}
   makeSource:=func()io.Reader{list:=make([]io.Reader,len(seq));for i,p:=range seq{list[i]=bytes.NewReader(p)};return io.MultiReader(list...)}
   total:=int64(0)
   for _,p:=range seq{total+=int64(len(p))}
   expected:=make([]string,(total+remotePartBytes-1)/remotePartBytes)
   original:=makeSource()
   for i:=range expected {
    h:=sha256.New()
    _,err:=io.CopyN(h,original,min(remotePartBytes,total-int64(i)*remotePartBytes));mustOK(t,err)
    expected[i]=hex.EncodeToString(h.Sum(nil))
   }
   for pair:=range 3{for j:=range 2 {
    arm:=(pair+j)%2;ma1525BufferReuse=arm==1
    var mu sync.Mutex
    counts:=make([]int,len(expected))
    completed:=false
    reqErr:=""
    reject:=func(w http.ResponseWriter,s string){mu.Lock();if reqErr==""{reqErr=s};mu.Unlock();http.Error(w,s,400)}
    server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
     if r.Header.Get("Authorization")=="" {reject(w,"missing request signature");return}
     q:=r.URL.Query()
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
      mu.Lock();counts[number-1]++;first:=counts[number-1]==1;mu.Unlock()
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
    rs:=newRemoteStore(remoteConfig{Endpoint:server.URL,Bucket:"bench",Prefix:"ma1525",StoreID:"bounded-multipart",Region:"us-east-1"})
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
    for i,n:=range counts{want:=1;if i==1{want+=v.wantRetry};if n!=want{t.Fatal("part count",i,n,want)}}
    mu.Unlock()
    t.Logf("MA1525 exact fixture=%s pair=%d arm=%d logical=%d parts=%d retries=%d heap_bytes=%d wall_ns=%d",v.name,pair,arm,total,len(expected),rs.stats.Retries.Load(),after.TotalAlloc-before.TotalAlloc,wall.Nanoseconds())
   }}
  })
 }
}
