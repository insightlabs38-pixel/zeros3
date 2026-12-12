package main

import (
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "slices"
 "testing"
 "time"
)

func ma2415PageSHA(p listMultipartUploadsPage) [32]byte {
 h:=sha256.New()
 str:=func(x string){h.Write(binary.AppendUvarint(nil,uint64(len(x))));h.Write([]byte(x))}
 str(p.nextKeyMarker);str(p.nextUploadIDMarker)
 if p.truncated {str("truncated")}
 for _,u:=range p.uploads{str(u.key);str(u.uploadID)}
 var out [32]byte
 copy(out[:],h.Sum(nil))
 return out
}

func ma2415At(target time.Time){if delay:=time.Until(target);delay>0{time.Sleep(delay)}}
func ma2415P95(in []time.Duration)int64 {
 q:=slices.Clone(in);slices.Sort(q)
 return q[(len(q)*95+99)/100-1].Nanoseconds()
}

func TestMA2415ScheduledWriterWait(t *testing.T){
 defer func(){ma2412Mode=0}()
 for _,interval:=range []time.Duration{42*time.Millisecond,13*time.Millisecond}{
  for r:=range 3 {
   for j:=range 3 {
    mode:=(r+j)%3
    t.Run(fmt.Sprintf("%d/%d/%d",interval,time.Duration(r),mode),func(t *testing.T){
       s:=ma2412Uploads(65536)
       const id="@writer-hidden-roster"
       prev:=&multipartUpload{bucket:"other",key:"not-listed",uploadID:id}
       next:=&multipartUpload{bucket:"other",key:"still-not-listed",uploadID:id}
       s.uploads[id]=prev
       ma2412Mode=0
       ref,e:=s.ListMultipartUploads("b","","","","",1000);mustOK(t,e)
       if !ref.truncated || len(ref.uploads)!=1000{t.Fatal("unexpected initial exact page")}
       want:=ma2415PageSHA(ref)
       ma2412Mode=mode;ma2412Collect.Store(0)
       const reads=24
       const writes=360
       readElapsed:=make([]time.Duration,reads)
       lockWait:=make([]time.Duration,writes)
       writerLag:=make([]time.Duration,writes)
       scheduledWait:=make([]time.Duration,writes)
       start:=time.Now().Add(25*time.Millisecond)
       done:=make(chan struct{})
       var stable bool=true
       go func(){
          defer close(done)
          for i:=range writes{
             when:=start.Add(time.Duration(i)*3*time.Millisecond+time.Millisecond)
             ma2415At(when)
             before:=time.Now()
             s.mu.Lock()
             acquired:=time.Now()
             if i%2==0{s.uploads[id]=next}else{s.uploads[id]=prev}
             s.mu.Unlock()
             lockWait[i]=acquired.Sub(before)
             writerLag[i]=before.Sub(when)
             scheduledWait[i]=acquired.Sub(when)
          }
       }()
       var tail listMultipartUploadsPage
       var operationErr error
       for i:=range reads {
          when:=start.Add(time.Duration(i)*interval)
          ma2415At(when)
          tail,operationErr=s.ListMultipartUploads("b","","","","",1000)
          readElapsed[i]=time.Since(when)
          if operationErr!=nil || !tail.truncated || len(tail.uploads)!=1000 ||
             tail.nextKeyMarker!=ref.nextKeyMarker || tail.nextUploadIDMarker!=ref.nextUploadIDMarker {stable=false}
       }
       <-done
       if !stable||ma2415PageSHA(tail)!=want{t.Fatal("signed-shape exact keys/cursors changed")}
       t.Logf("MA2415 row interval_ms=%d rep=%d mode=%d sha=%x writer_acquire_p95_ns=%d writer_dispatch_p95_ns=%d writer_scheduled_p95_ns=%d list_scheduled_p95_ns=%d mean_collection_ns=%d",
         interval.Milliseconds(),r,mode,want,ma2415P95(lockWait),ma2415P95(writerLag),ma2415P95(scheduledWait),ma2415P95(readElapsed),ma2412Collect.Load()/reads)
    })
   }
  }
 }
}
