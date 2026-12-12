//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2161CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}

func TestMA2161KeepUsesOriginalComponentIdentity(t *testing.T) {
 defer ma2161Mode.Store(0)
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"curl-*.tar.gz"))
 if e!=nil||len(paths)!=4 {t.Fatal("pinned sources",e)}
 data:=lr651Tar(t,paths[len(paths)-1])
 var names []string
 for k,v:=range data {if len(v)>=64<<10{names=append(names,k)}};slices.Sort(names)
 l:=newAuthLab(t)
 for ci,n:=range []int{1,64,4096,0} {
   key:=fmt.Sprint(n)
   body:=data[names[ci]][:64<<10]
   if n==0{body=df6RawFrame(body[:20<<10],64,true)}
   l.put(key,body)
   r:=&authRecord{SHA:sha256.Sum256(body),Size:int64(len(body)),Gen:1,Form:authFormPin}
   if n==0 {
     root,_,e:=l.s.repConstructOpt(l.man(key),bytes.NewReader(body),nil,0,true,nil,nil,false);mustOK(t,e)
     r.Form=authFormRep;r.Root=root
   } else {
     for i:=range n {
       a,b:=i*len(body)/n,(i+1)*len(body)/n
       h,e:=l.s.casWrite(body[a:b]);mustOK(t,e)
       r.Pieces=append(r.Pieces,authPiece{h,int64(b-a)})
     }
   }
   mustOK(t,l.s.authPublish(r))
   rr,e:=l.s.authLoad(r.SHA);mustOK(t,e)
   nd:=&rgNode{cur:rr,sha:rr.SHA,size:rr.Size,live:true}
   for _,current:=range []bool{false,true} {
    for _,warm:=range []bool{false,true} {
      t.Run(fmt.Sprintf("%d-%t-%t",n,current,warm),func(t *testing.T){
       newGraph:=func()*rgGraph{
          return &rgGraph{s:l.s,pol:OptimizePolicy{PriceCurrentStorage:current},cid:map[[32]byte]int32{},idx:map[[32]byte]int32{},block:4096,grouped:true}
       }
       ma2161Mode.Store(0)
       ref:=newGraph()
       want,e:=ref.keepOpt(nd);mustOK(t,e)
       loops:=max(12,3500/max(16,n))
       for rep:=range 7{
        for j:=range 4{
         mode:=(rep+j)%4
         ma2161Mode.Store(int32(mode))
         cached:=newGraph()
         if warm{_,e:=cached.keepOpt(nd);mustOK(t,e)}
         runtime.GC()
         var a,b runtime.MemStats
         runtime.ReadMemStats(&a)
         start,cpu0:=time.Now(),ma2161CPU(t)
         var out *rgOpt
         for range loops{
          if !warm {cached=newGraph()}
          out,e=cached.keepOpt(nd);mustOK(t,e)
         }
         wall,cpu:=time.Since(start).Nanoseconds(),ma2161CPU(t)-cpu0
         runtime.ReadMemStats(&b)
         if !reflect.DeepEqual(out,want)||!reflect.DeepEqual(cached.cid,ref.cid)||!slices.Equal(cached.csha,ref.csha)||!slices.Equal(cached.cphys,ref.cphys)||!slices.Equal(cached.craw,ref.craw)||!slices.Equal(cached.clen,ref.clen){t.Fatal("exact keep layout and costs",mode)}
         t.Logf("MA2161 row pieces=%d current=%t warm=%t comps=%d rep=%d mode=%d loops=%d alloc=%d cpu=%d wall=%d",n,current,warm,len(ref.cid),rep,mode,loops,b.TotalAlloc-a.TotalAlloc,cpu,wall)
        }
       }
      })
    }
   }
 }
}
