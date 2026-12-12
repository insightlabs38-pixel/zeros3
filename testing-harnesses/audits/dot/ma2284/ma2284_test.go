//go:build linux

package main

import (
 "compress/gzip"
 "crypto/sha256"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "syscall"
 "testing"
)

func ma2284CPU() int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA2284ContextPartitionExact(t *testing.T){
 g1CDCSpecific(t,"layout")
 defer ma2284Split.Store(false)
 src:=filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-1.28.3.tar.gz")
 f,e:=os.Open(src);mustOK(t,e)
 l,e:=gzip.NewReader(f);mustOK(t,e)
 body,e:=io.ReadAll(l);mustOK(t,e);mustOK(t,l.Close());mustOK(t,f.Close())
 ops:=df83Workload(t,"json",2284)
 for _,lane:=range []string{"small-only","mixed","large-only"}{
  t.Run(lane,func(t *testing.T){
   var batch []compactCandidate
   all:=map[[32]byte][]byte{}
   add:=func(b []byte){
    d:=sha256.Sum256(b)
    if _,ok:=all[d];ok{return}
    all[d]=b;batch=append(batch,compactCandidate{sum:d,size:int64(len(b))})
   }
   if lane!="large-only"{for i:=range 1024{add(ops[i].body)}}
   if lane!="small-only"{
    for i:=0;i+32768<=len(body)&&i<8192*640;i+=640{add(body[i:i+32768])}
   }
   if lane!="small-only"&&len(batch)<4096{t.Fatal("not enough meaningful large descriptors",len(batch))}
   var target [32]byte
   var targetLen int
   for rep:=range 6{
    for arm:=range 3{
     mode:=(rep+arm)%3;ma2284Split.Store(mode==1)
     c:=newPackCompressor()
     runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before)
     reads:=0
     read:=func(d [32]byte)([]byte,error){reads++;return all[d],nil}
     start:=ma2284CPU()
     ctx:=chooseSmallRecordContext(batch,read,c)
     cpu:=ma2284CPU()-start;runtime.ReadMemStats(&after)
     var hash [32]byte
     n:=0
     if ctx!=nil{hash=sha256.Sum256(ctx.data);n=len(ctx.data)}
     if rep==0&&arm==0{target,targetLen=hash,n}
     if hash!=target||n!=targetLen||lane=="large-only"&&reads!=0{t.Fatal("context choice or descriptor guard changed",lane,mode)}
     t.Logf("MA2284 row lane=%s rep=%d mode=%d batch=%d context=%d reads=%d cpu=%d alloc=%d allocs=%d digest=%x",lane,rep,mode,len(batch),n,reads,cpu,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs,hash)
    }
   }
  })
 }
}
