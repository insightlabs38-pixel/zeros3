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

func ma2183CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
func TestMA2183FixedHistoryMissingCDCPricing(t *testing.T) {
 defer ma2182Mode.Store(0)
 files,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"zstd-*.tar.gz"))
 if e!=nil||len(files)<3 {t.Fatal("pinned release inputs",e)}
 data:=lr651Tar(t,files[len(files)-1])
 var names []string
 for k,v:=range data{if len(v)>=96<<10{names=append(names,k)}};slices.Sort(names)
 for _,shape:=range []string{"burst","alternating","unique"}{
  t.Run(fmt.Sprint(shape),func(t *testing.T){
   l:=newAuthLab(t)
   var body []byte
   for i:=range 20 {
      at:=i%10
      if shape=="burst"{at=0}
      body=append(body,data[names[at%len(names)]][:96<<10]...)
   }
   if shape=="unique" {
      raw,e:=os.ReadFile(files[1]);mustOK(t,e)
      body=raw[:min(len(raw),len(body))]
   }
   l.put("target",body)
   r:=&authRecord{SHA:sha256.Sum256(body),Size:int64(len(body)),Form:authFormPin,Gen:1}
   for i:=0;i<len(body);i+=16<<10{
      p:=body[i:min(i+(16<<10),len(body))]
      h,e:=l.s.casWrite(p);mustOK(t,e);r.Pieces=append(r.Pieces,authPiece{h,int64(len(p))})
   }
   mustOK(t,l.s.authPublish(r))
   l.reclaim()
   _,out,e:=l.s.GetObject("b","target")
   if e!=nil||!bytes.Equal(out,body){t.Fatal("exact reclaimed original",e)}
   man:=l.man("target")
   ps,e:=chunkPieces(man);mustOK(t,e)
   set:=map[[32]byte]bool{}
   missing:=0
   for _,p:=range ps{
      if n,e:=l.s.casStat(p.SHA);e!=nil||n!=p.Len{
        set[p.SHA]=true
        missing++
      }
   }
   if shape=="burst" && missing-len(set)<2 {t.Fatal("expected repeated missing raw chunks",len(ps),missing,len(set))}
   nd:=&rgNode{obj:&authObj{man:man,key:"target",bucket:"b"},sha:r.SHA,size:r.Size,cur:r}
   g:=&rgGraph{s:l.s,cid:map[[32]byte]int32{}}
   ma2182Mode.Store(0)
   expect:=g.chunkPrices(nd,out)
   for rep:=range 7{
    for j:=range 6{
      mode:=(rep+j)%6
      ma2182Mode.Store(int32(mode));ma2182Compressed.Store(0);ma2182Reused.Store(0)
      runtime.GC()
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a)
      ts,c0:=time.Now(),ma2183CPU(t)
      for range 9{if !slices.Equal(g.chunkPrices(nd,out),expect){t.Fatal("identical planned prices")}}
      wall,cpu:=time.Since(ts).Nanoseconds(),ma2183CPU(t)-c0
      runtime.ReadMemStats(&b)
      t.Logf("MA2183 row shape=%s body=%d chunks=%d missing=%d unique_missing=%d rep=%d mode=%d calls=%d reused=%d alloc=%d cpu=%d wall=%d",shape,len(body),len(ps),missing,len(set),rep,mode,ma2182Compressed.Load(),ma2182Reused.Load(),b.TotalAlloc-a.TotalAlloc,cpu,wall)
    }
   }
  })
 }
}
