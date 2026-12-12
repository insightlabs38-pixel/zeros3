//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "syscall"
 "sync/atomic"
 "testing"
 "time"
)

func ma2168CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
func TestMA2168ValidatedGenerationDuringPublication(t *testing.T){
 defer ma2168Mode.Store(0)
 originalSync:=agSync
 var syncNs,syncCalls atomic.Int64
 agSync=func(f *os.File)error{
    start:=time.Now()
    e:=originalSync(f)
    syncNs.Add(time.Since(start).Nanoseconds())
    syncCalls.Add(1)
    return e
 }
 defer func(){agSync=originalSync}()
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"zstd-*.tar.gz"))
 if e!=nil||len(paths)<3 {t.Fatal("zstd release corpus",e)}
 data:=lr651Tar(t,paths[len(paths)-1])
 var names []string
 for k,v:=range data {if len(v)>=64<<10{names=append(names,k)}};slices.Sort(names)
 b9Grouped(t,256<<10)
 for _,pieces:=range []int{1,64,1024,4096,0}{
  t.Run(fmt.Sprint(pieces),func(t *testing.T) {
   ma2168Mode.Store(0)
   src:=data[names[pieces%len(names)]][:64<<10]
   l:=newAuthLab(t)
   mustOK(t,l.s.ensureFeature(agFeature))
   rec:=&authRecord{Gen:1,Size:int64(len(src)),SHA:sha256.Sum256(src),Form:authFormPin}
   if pieces==0 {
     src=df6RawFrame(src[:20<<10],64,true)
     l.put("target",src)
     root,_,e:=l.s.repConstructOpt(l.man("target"),bytes.NewReader(src),nil,0,true,nil,nil,false);mustOK(t,e)
     rec=&authRecord{Gen:1,Size:int64(len(src)),SHA:sha256.Sum256(src),Form:authFormRep,Root:root}
   } else {
     l.put("target",src)
     for i:=range pieces {
        v:=src[i*len(src)/pieces:(i+1)*len(src)/pieces]
        h,e:=l.s.casWrite(v);mustOK(t,e)
        rec.Pieces=append(rec.Pieces,authPiece{h,int64(len(v))})
     }
   }
   l.close()
   rounds:=max(12,64/max(1,pieces/64))
   var expected [][32]byte
   for rep:=range 7 {
    for j:=range 2 {
     mode:=int32((rep+j)%2)
     ma2168Mode.Store(mode)
     d,e:=os.MkdirTemp(os.Getenv("TMPDIR"),"trial-");mustOK(t,e)
     mustOK(t,os.CopyFS(d,os.DirFS(l.dir)))
     s,e:=OpenStore(d);mustOK(t,e)
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     sync0,count0:=syncNs.Load(),syncCalls.Load()
     start,cpu0:=time.Now(),ma2168CPU(t)
     for n:=range rounds {
       rec.Gen=uint64(n+1)
       mustOK(t,s.authPublish(rec))
     }
     wall,cpu:=time.Since(start).Nanoseconds(),ma2168CPU(t)-cpu0
     syncWall,syncCount:=syncNs.Load()-sync0,syncCalls.Load()-count0
     runtime.ReadMemStats(&b)
     s.Close()
     var sums [][32]byte
     for _,p:=range b9Groups(t,d){f,e:=os.ReadFile(p);mustOK(t,e);sums=append(sums,sha256.Sum256(f))}
     if rep==0&&mode==0 {expected=sums;if len(expected)==0{t.Fatal("group journal absent")}}
     if !slices.Equal(expected,sums) {t.Fatal("complete journal changed",rep,mode)}
     s,e=OpenStore(d);mustOK(t,e)
     _,out,e:=s.GetObject("b","target")
     if e!=nil||!bytes.Equal(out,src){t.Fatal("body after reopen",e)}
     s.Close()
     mustOK(t,os.RemoveAll(d))
     t.Logf("MA2168 row pieces=%d rep=%d mode=%d commits=%d groups=%d alloc=%d cpu=%d wall=%d sync_wall=%d sync_calls=%d",pieces,rep,mode,rounds,len(sums),b.TotalAlloc-a.TotalAlloc,cpu,wall,syncWall,syncCount)
    }
   }
  })
 }
}
