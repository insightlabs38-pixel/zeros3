package main

import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "runtime"
 "testing"
 "time"
)

func TestMA2511BoundedSignedReuse(t *testing.T) {
 for _, count := range []int{48,384} {
  t.Run(fmt.Sprint(count),func(t *testing.T) {
   for rep:=0;rep<3;rep++ {
    for _,arm:=range [3][3]int{{0,1,2},{1,2,0},{2,0,1}}[rep] {
     p:=newDF86ReplPeers(t,count)
     data:=bytes.Repeat([]byte("distinct metadata, one shared body\n"),256)
     meta:=fmt.Sprintf("m%0400d",0)
     for i:=0;i<count;i++ {
      _,err:=p.src.store.PutObject("source",fmt.Sprintf("objects/%05d",i),data,"text/plain",map[string]string{"typ":meta,"seq":fmt.Sprint(i)})
      mustOK(t,err)
     }
     objects,_,err:=namespaceReplicationObjects(p.cfg);mustOK(t,err)
     sess:=newSyncSession()
     src,err:=sess.discover(p.cfg.Source);mustOK(t,err)
     dst,err:=sess.discover(p.cfg.Dest);mustOK(t,err)
     w:=&nativeReplWindow{objects:objects}
     mustOK(t,planNativeReplWindow(p.cfg,w))
     expected,err:=json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version:nativeBatchVersion,Items:w.commits});mustOK(t,err)
     retained:=cap(w.commitBody)
     if !bytes.Equal(expected,w.commitBody)||len(w.commits)!=count||len(w.want)!=1||retained>1<<20 { t.Fatalf("not exercising bounded reuse: prepared=%d commits=%d want=%d",retained,len(w.commits),len(w.want)) }
     if arm!=2 {w.commitBody=nil}
     // Transparent observation: verification still happens in the real server.
     gotWire:=make(chan []byte,1)
     p.intercept=func(rw http.ResponseWriter,r *http.Request)bool{
      if r.URL.Path!=nativeBatchCommit{return false}
      body,e:=io.ReadAll(io.LimitReader(r.Body,maxNativeBatchBytes+1))
      if e!=nil{t.Error(e);return true}
      r.Body.Close()
      r.Body=io.NopCloser(bytes.NewReader(body))
      select {case gotWire<-body: default:t.Error("unexpected duplicate commit")}
      return false
     }
     result:=nsReplicateResult{Discovered:len(objects)}
     var a,b runtime.MemStats
     runtime.GC()
     runtime.ReadMemStats(&a)
     at:=time.Now()
     delivered,err:=runNativeReplWindow(p.cfg,src,dst,4,w,nil,&result)
     took:=time.Since(at)
     runtime.ReadMemStats(&b)
     mustOK(t,err)
     if w.commitBody!=nil||!result.OK()||result.Replicated!=count||len(delivered)!=1||result.Stats.UniqueChunksUploaded!=1 {t.Fatalf("wrong outcome: %+v",result)}
     select {case got:=<-gotWire:if !bytes.Equal(got,expected){t.Fatal("signed wire differs")};default:t.Fatal("no signed wire observed")}
     for _,item:=range objects {
      _,got,e:=p.dst.store.GetObject("destination","replica/"+item.Key[len("objects/"):]);mustOK(t,e)
      if !bytes.Equal(got,data){t.Fatal("stored object differs")}
     }
     t.Logf("MA2511 n=%d rep=%d arm=%d ns=%d allocated=%d wire=%d retained-while-planning=%d",count,rep,arm,took.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,len(expected),retained)
    }
   }
  })
 }
}
