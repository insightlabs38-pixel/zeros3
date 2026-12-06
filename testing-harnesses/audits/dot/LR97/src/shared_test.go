package main

import(
 "bytes"
 "fmt"
 "os"
 "runtime"
 "slices"
 "sync"
 "testing"
 "time"
)

func TestLR97ConcurrentSharedOpen(t *testing.T){
 root:=os.Getenv("MA159_STORE")
 for _,jobs:=range []int{1,4,12,24}{
  for rep:=0;rep<6;rep++{
   ready:=make(chan struct{})
   errs:=make(chan error,jobs)
   lat:=make([]int64,jobs)
   var wg sync.WaitGroup
   var start time.Time
   for i:=range jobs{
    wg.Go(func(){
     <-ready
     s,e:=OpenStoreShared(root)
     lat[i]=time.Since(start).Nanoseconds()
     if e!=nil{errs<-e;return}
     if s.ns.gen==nil||s.CheckpointFallback()!=nil||s.ns.gen.meta.Obj.Rows!=4200{errs<-fmt.Errorf("published fixture not used");_ = s.Close();return}
     _,v,e:=s.GetObject("b00","artifact/sequence/pipeline/open-history/file-00000420")
     if e!=nil||!bytes.Equal(v,[]byte("row:00000420")){errs<-fmt.Errorf("namespace mismatch %v",e);_ = s.Close();return}
     errs<-s.Close()
    })
   }
   var a,b runtime.MemStats
   runtime.GC();runtime.ReadMemStats(&a)
   start=time.Now();close(ready);wg.Wait();ns:=time.Since(start).Nanoseconds()
   runtime.ReadMemStats(&b);close(errs)
   for e:=range errs{if e!=nil{t.Fatal(e)}}
   slices.Sort(lat)
   fmt.Printf("LR97OPEN %d %d %d %d %d\n",jobs,rep,ns,lat[(len(lat)*95+99)/100-1],b.TotalAlloc-a.TotalAlloc)
  }
 }
}
