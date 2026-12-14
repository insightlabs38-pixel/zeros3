package main

import (
    "errors"
    "fmt"
    "net/http"
    "runtime"
    "strings"
    "syscall"
    "testing"
    "time"
)

func ma3086CPU()int64{
    var r syscall.Rusage
    if err:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);err!=nil{panic(err)}
    return r.Utime.Nano()+r.Stime.Nano()
}
func TestMA3086FreshBatches(t *testing.T){
   defer ma3081Arm.Store(0)
   orders:=[5][4]uint32{{0,1,3,4},{4,3,1,0},{3,0,4,1},{1,4,0,3},{0,4,1,3}}
   const rows,batches=128,3
   for _,txn:=range []bool{false,true}{
      t.Run(fmt.Sprintf("txn=%v",txn),func(t *testing.T){
         df56Writer(t,txn)
         store,ts,sign:=z209Server(t,"us-east-1")
         keys:=make([]string,rows)
         for i:=range keys{keys[i]=fmt.Sprintf("release/%s/%04d",strings.Repeat("module/",23),i)}
         body:=deleteRequestXML(false,keys...)
         done:=make([]string,0,60)
         firstBody:=""
         for rep,order:=range orders{
            for _,arm:=range order{
                ma3081Arm.Store(0)
                bucketNames:=make([]string,batches)
                for j:=range bucketNames{
                    bucketNames[j]=fmt.Sprintf("trial-%02d-%d-%d",rep,arm,j)
                    b:=bucketNames[j]
                    if e:=store.CreateBucket(b);e!=nil{t.Fatal(e)}
                    for _,k:=range keys{if _,e:=store.PutObject(b,k,[]byte("real payload"),"",nil);e!=nil{t.Fatal(e)}}
                }
                if store.txnOn()!=txn{t.Fatalf("unexpected publication mode: want %t",txn)}
                ma3081Arm.Store(arm)
                runtime.GC()
                var alloc,bytesAllocated uint64
                var cpu,wall int64
                for _,bucket:=range bucketNames{
                   store.journal.mu.Lock();startSeq:=store.journal.nextSeq;store.journal.mu.Unlock()
                   var before,after runtime.MemStats
                   runtime.ReadMemStats(&before);c:=ma3086CPU();now:=time.Now()
                   code,got:=z209Do(t,ts,sign,http.MethodPost,"/"+bucket+"?delete",body)
                   wall+=time.Since(now).Nanoseconds();cpu+=ma3086CPU()-c;runtime.ReadMemStats(&after)
                   alloc+=after.Mallocs-before.Mallocs;bytesAllocated+=after.TotalAlloc-before.TotalAlloc
                   if code!=200||strings.Contains(got,"<Error>"){t.Fatalf("batch rejected %d %.200s",code,got)}
                   if firstBody==""{firstBody=got}
                   if got!=firstBody{t.Fatal("wire response differed")}
                   store.journal.mu.Lock();endSeq:=store.journal.nextSeq;store.journal.mu.Unlock()
                   if endSeq-startSeq!=rows{t.Fatalf("durable frame count changed %d",endSeq-startSeq)}
                   for _,key:=range []string{keys[0],keys[len(keys)-1]}{
                       if _,_,e:=store.HeadObject(bucket,key);!errors.Is(e,errNoSuchKey){t.Fatalf("acknowledged delete %s %v",key,e)}
                   }
                   done=append(done,bucket)
                }
                t.Logf("MA3086_PAIR txn=%t rep=%d arm=%d cpu=%d wall=%d bytes=%d allocs=%d",txn,rep,arm,cpu/batches,wall/batches,bytesAllocated/batches,alloc/batches)
            }
         }
         if e:=store.Close();e!=nil{t.Fatal(e)}
         reopened,e:=OpenStore(store.root);if e!=nil{t.Fatal(e)};defer reopened.Close()
         for _,bucket:=range done{
             for _,key:=range []string{keys[0],keys[len(keys)-1]}{
                 vs,cur,e:=reopened.ListVersions(bucket,key)
                 if e!=nil||cur!=nil||len(vs)!=1||vs[0].reason!=historyReasonDeleted{t.Fatalf("reopened wrong history: %s %s %v",bucket,key,e)}
             }
         }
         t.Logf("MA3086 exact signed real batches=%d txn=%t",len(done),txn)
      })
   }
}
