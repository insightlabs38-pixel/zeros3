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

func ma2164CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
func TestMA2164NestedWriterCRCEndToEnd(t *testing.T) {
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"curl-*.tar.gz"))
 if e!=nil||len(paths)!=4 {t.Fatal("pinned curl sources",e)}
 data:=lr651Tar(t,paths[2])
 var names []string
 for k,v:=range data {if len(v)>=32<<10 {names=append(names,k)}};slices.Sort(names)
 for ci,pc:=range []int{1,64,512,1024,4096,34000,0} {
  t.Run(fmt.Sprint(pc),func(t *testing.T){
   src:=data[names[ci]][:32<<10]
   block:=src[:32]
   var rec *authRecord
   if pc==0 {
      l:=newAuthLab(t)
      raw:=df6RawFrame(src[:20<<10],64,true)
      l.put("rep",raw)
      root,_,e:=l.s.repConstructOpt(l.man("rep"),bytes.NewReader(raw),nil,0,true,nil,nil,false)
      mustOK(t,e)
      rec=&authRecord{SHA:sha256.Sum256(raw),Size:int64(len(raw)),Gen:1,Form:authFormRep,Root:root}
   } else if pc==1 {
      rec=&authRecord{SHA:sha256.Sum256(src),Gen:1,Form:authFormPin,Size:int64(len(src)),Pieces:[]authPiece{{sha256.Sum256(src),int64(len(src))}}}
   } else if pc==64 {
      rec=&authRecord{SHA:sha256.Sum256(src),Gen:255,Form:authFormDelta,Depth:1,Size:int64(len(src)),Sketch:make([]uint64,16),
         Bases:[]xdBaseRef{{SHA:sha256.Sum256(data[names[0]]),Size:int64(len(data[names[0]]))}}}
      for i:=0;i<len(src);i+=512 {v:=src[i:i+512];rec.Pieces=append(rec.Pieces,authPiece{sha256.Sum256(v),int64(len(v))})}
   } else {
      body:=bytes.Repeat(block,pc)
      rec=&authRecord{SHA:sha256.Sum256(body),Gen:300,Form:authFormPin,Size:int64(len(body)),Pieces:make([]authPiece,pc)}
      piece:=authPiece{sha256.Sum256(block),int64(len(block))}
      for i:=range rec.Pieces {rec.Pieces[i]=piece}
   }
   b,e:=rec.marshal();mustOK(t,e);want:=agFrame(agRecordFrame,b)
   loops:=max(12,12000/max(1,pc/5))
   for rep:=range 7 {
    for arm:=range 2 {
     mode:=3+4*((rep+arm)%2)
     f,e:=ma2151Frame(rec,mode);mustOK(t,e)
     if !bytes.Equal(f,want){t.Fatal("identical frame and nested CRC",pc,mode)}
     k,p,n,valid:=agParse(f)
     rr,e:=unmarshalAuthRecord(p);mustOK(t,e)
     if !valid||k!=agRecordFrame||n!=int64(len(f))||rr.SHA!=rec.SHA||!slices.Equal(rr.Pieces,rec.Pieces) {t.Fatal("complete original frame",pc,mode)}
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     start,cpu0:=time.Now(),ma2164CPU(t)
     var sum int
     for range loops {v,e:=ma2151Frame(rec,mode); if e!=nil{t.Fatal(e)};sum+=len(v)}
     wall,cpu:=time.Since(start).Nanoseconds(),ma2164CPU(t)-cpu0
     runtime.ReadMemStats(&b)
     if sum!=loops*len(want){t.Fatal(sum)}
     t.Logf("MA2164 row case=%d pieces=%d frame=%d rep=%d mode=%d loops=%d alloc=%d cpu=%d wall=%d",ci,pc,len(want),rep,mode,loops,b.TotalAlloc-a.TotalAlloc,cpu,wall)
    }
   }
  })
 }
}
