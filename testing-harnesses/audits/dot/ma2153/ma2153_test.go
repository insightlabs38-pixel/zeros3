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
 "testing"
 "time"
)

func ma2153CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
func TestMA2153AuthorityClosureTypedPieces(t *testing.T) {
 defer ma2153Mode.Store(0)
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-*.tar.gz"))
 if e!=nil||len(paths)<3 {t.Fatal("pinned nginx release corpus",e)}
 data:=lr651Tar(t,paths[len(paths)-1])
 var names []string
 for k,v:=range data {if len(v)>=64<<10 {names=append(names,k)}};slices.Sort(names)
 if len(names)<4 {t.Fatal("source shapes")}
 l:=newAuthLab(t)
 for ci,pc:=range []int{1,64,4096,0} {
  t.Run(fmt.Sprint(pc),func(t *testing.T){
    src:=data[names[ci]][:64<<10]
    var rec *authRecord
    if pc==0 {
      raw:=df6RawFrame(src[:20<<10],64,true)
      l.put("rep",raw)
      root,_,e:=l.s.repConstructOpt(l.man("rep"),bytes.NewReader(raw),nil,0,true,nil,nil,false)
      mustOK(t,e)
      rec=&authRecord{SHA:sha256.Sum256(raw),Size:int64(len(raw)),Gen:1,Form:authFormRep,Root:root}
    } else {
      l.put(fmt.Sprint(pc),src)
      rec=&authRecord{SHA:sha256.Sum256(src),Size:int64(len(src)),Gen:1,Form:authFormPin}
      for i:=range pc {
        a,b:=i*len(src)/pc,(i+1)*len(src)/pc
        h,e:=l.s.casWrite(src[a:b]);mustOK(t,e)
        rec.Pieces=append(rec.Pieces,authPiece{h,int64(b-a)})
      }
    }
    loops:=max(14,7000/max(16,pc))
    for rep:=range 7 {
     for arm:=range 4 {
      mode:=(rep+arm)%4
      ma2153Mode.Store(int32(mode))
      runtime.GC()
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a)
      start,cpu0:=time.Now(),ma2153CPU(t)
      for range loops {mustOK(t,l.s.authCheckClosure(rec))}
      wall,cpu:=time.Since(start).Nanoseconds(),ma2153CPU(t)-cpu0
      runtime.ReadMemStats(&b)
      t.Logf("MA2153 row case=%d pieces=%d rep=%d mode=%d loops=%d alloc=%d cpu=%d wall=%d",ci,pc,rep,mode,loops,b.TotalAlloc-a.TotalAlloc,cpu,wall)
     }
    }
    ma2153Mode.Store(3)
    mustOK(t,l.s.authPublish(rec))
    l.close(); l.open()
    name:=fmt.Sprint(pc);if pc==0 {name="rep"}
    _,got,e:=l.s.GetObject("b",name)
    if e!=nil||!bytes.Equal(got,l.want[name]) {t.Fatal("exact body after normal publication",e)}
  })
 }
}
