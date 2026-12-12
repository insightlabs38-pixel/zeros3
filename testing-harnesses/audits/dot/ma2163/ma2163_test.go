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

func ma2163CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}

func TestMA2163ValidatedGenerationRead(t *testing.T) {
 p,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-*.tar.gz"))
 if e!=nil||len(p)<3 {t.Fatal("release inputs",e)}
 data:=lr651Tar(t,p[len(p)-1])
 var names []string
 for k,v:=range data {if len(v)>=64<<10 {names=append(names,k)}};slices.Sort(names)
 for _,grouped:=range []bool{false,true} {
  t.Run(fmt.Sprint(grouped),func(t *testing.T){
   if grouped {b9Grouped(t,256<<10)}
   l:=newAuthLab(t)
   for j,n:=range []int{1,64,4096,0,-64} {
    key:=fmt.Sprint(n)
    src:=data[names[j]][:64<<10]
    if n==0{src=df6RawFrame(src[:20<<10],64,true)}
    l.put(key,src)
    rec:=&authRecord{Gen:1,SHA:sha256.Sum256(src),Size:int64(len(src)),Form:authFormPin}
    if n==0{
      root,_,e:=l.s.repConstructOpt(l.man(key),bytes.NewReader(src),nil,0,true,nil,nil,false)
      mustOK(t,e); rec.Form,rec.Root=authFormRep,root
    } else {
      raw:=src
      width:=n
      if n<0 {
         width=-n
         base:=bytes.Clone(src[:256])
         baseID,e:=g1Pin(l.s,base);mustOK(t,e)
         ops:=[]xdOp{{base:0,tpos:0,n:256},{base:-1,tpos:256,n:int64(len(src)-256),lit:src[256:]}}
         var bases []xdBaseRef
         raw,bases,e=xdEncodeOpsPol(df16Srcs([][]byte{base}),ops,src,rec.SHA,xdEncOpts{span:16<<10,coding:true});mustOK(t,e)
         if len(bases)!=1||bases[0].SHA!=baseID {t.Fatal("delta base")}
         rec.Form,rec.Bases,rec.Depth=authFormDelta,bases,1
      }
      for i:=range width {
       a,b:=i*len(raw)/width,(i+1)*len(raw)/width
       h,e:=l.s.casWrite(raw[a:b]);mustOK(t,e)
       rec.Pieces=append(rec.Pieces,authPiece{h,int64(b-a)})
      }
    }
    mustOK(t,l.s.authPublish(rec))
    if l.s.agOn()!=grouped {t.Fatal("fixture path")}
    for rep:=range 7 {
     for arm:=range 4 {
      mode:=(rep+arm)%4
      detail:=mode!=2
      runtime.GC()
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a)
      ts,c0:=time.Now(),ma2163CPU(t)
      k:=max(40,10000/max(16,n/2))
      for range k {
       var r *authRecord
       var e error
       if mode==0{r,e=l.s.ma2163StockLoad(rec.SHA)}else{r,e=l.s.authLoadRecord(rec.SHA,detail,mode==3)}
       if e!=nil||r==nil||r.Gen!=rec.Gen||r.SHA!=rec.SHA||r.Size!=rec.Size{t.Fatal("same validated generation",e)}
       if detail&&!slices.Equal(r.Pieces,rec.Pieces) {t.Fatal("original detailed decoder")}
      }
      wall,cpu:=time.Since(ts).Nanoseconds(),ma2163CPU(t)-c0
      runtime.ReadMemStats(&b)
      t.Logf("MA2163 row grouped=%t pieces=%d rep=%d detail=%t mode=%d loads=%d alloc=%d cpu=%d wall=%d",grouped,n,rep,detail,mode,k,b.TotalAlloc-a.TotalAlloc,cpu,wall)
     }
    }
    l.close();l.open()
    _,resolved,e:=l.s.GetObject("b",key)
    if e!=nil||!bytes.Equal(resolved,src){t.Fatal("exact full read unaffected",e)}
   }
  })
 }
}
