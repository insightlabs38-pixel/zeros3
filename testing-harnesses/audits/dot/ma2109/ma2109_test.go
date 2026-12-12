package main

import (
 "crypto/sha256"
 "fmt"
 "io"
 "runtime"
 "slices"
 "sync/atomic"
 "testing"
 "time"
)

type ma2109CountReader struct {
 r io.ReaderAt
 calls, bytes atomic.Int64
}

func (r *ma2109CountReader) ReadAt(p []byte,off int64)(int,error){
 n,e:=r.r.ReadAt(p,off)
 r.calls.Add(1)
 r.bytes.Add(int64(n))
 return n,e
}

func TestMA2109NativeJournalBindingWork(t *testing.T) {
 defer ma2109Mode.Store(0)
 l:=newAuthLab(t)
 for i:=0;i<192;i++{
   key:=fmt.Sprintf("entry-%04d",i)
   l.put(key,[]byte("visible native journal work"))
 }
 log:=l.s.journal.log
 to,_:=l.s.journalEnd()
 if to<16<<10 {t.Fatal("valid journal has too little content",to)}
 for _,test:=range []struct{name string; block,end,priorTo int64}{
  {"whole-verified",4<<10,(to/(4<<10))*(4<<10),(to/(4<<10))*(4<<10)},
  {"partial-suffix",4<<10,to,(to/(4<<10))*(4<<10)},
  {"cold-small-cursor",nsHashBlock,to,0},
  {"cold-many-blocks",4<<10,to,0},
  {"empty",nsHashBlock,0,0},
 } {
  t.Run(test.name,func(t *testing.T){
   ma2109Mode.Store(0)
   prior,e:=journalBlockHashesN(log,test.priorTo,test.block,nil,0)
   if e!=nil {t.Fatal(e)}
   want,e:=journalBlockHashesN(log,test.end,test.block,nil,0)
   if e!=nil {t.Fatal(e)}
   for i,sum:=range want {
     off:=int64(i)*test.block
     v:=make([]byte,min(test.block,test.end-off))
     if _,e:=log.ReadAt(v,off); e!=nil {t.Fatal(e)}
     if sum!=sha256.Sum256(v){t.Fatal("canonical exact digest",i)}
   }
   for rep:=0;rep<7;rep++ {
    for arm:=0;arm<4;arm++ {
      m:=int32((arm+rep)%4)
      ma2109Mode.Store(m)
      r:=&ma2109CountReader{r:log}
      runtime.GC()
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a)
      start:=time.Now()
      for i:=0;i<35;i++ {
       got,e:=journalBlockHashesN(r,test.end,test.block,prior,test.priorTo)
       if e!=nil||!slices.Equal(got,want){t.Fatal("journal digest changed",test.name,m,e)}
      }
      ns:=time.Since(start).Nanoseconds()
      runtime.ReadMemStats(&b)
      wantRead:=(test.end-test.priorTo)*35
      if r.bytes.Load()!=wantRead {t.Fatal("physical logical journal reads",test.name,r.bytes.Load(),wantRead)}
      t.Logf("MA2109 row case=%s rep=%d mode=%d blocks=%d calls=%d read=%d alloc=%d wall=%d",test.name,rep,m,len(want),r.calls.Load(),r.bytes.Load(),b.TotalAlloc-a.TotalAlloc,ns)
    }
   }
  })
 }
}
