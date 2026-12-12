//go:build linux

package main

import (
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "slices"
 "strings"
 "syscall"
 "testing"
 "time"
)
func ma1947CPU(t *testing.T)int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{t.Fatal(e)}
 return r.Utime.Nano()+r.Stime.Nano()
}
func TestMA1947SplitPostingBuild(t *testing.T){
 p:=rsDefaultParams()
 for _,corpus:=range strings.Split(os.Getenv("MA1947_CORPORA"),":"){
 t.Run(filepath.Base(corpus),func(t *testing.T){
  b,e:=os.ReadFile(corpus);if e!=nil{t.Fatal(e)}
  for _,shape:=range []string{"spread","dense-prefix-control"}{
  t.Run(shape,func(t *testing.T){
   const count=4096
   feats:=make([][]rsFeat,count)
   lvls:=make([]uint8,count)
   rows:=0
   for i:=range feats{
    const stride=16<<10
    off:=(i*65171)%(len(b)-stride)
    data:=b[off:off+stride]
    lvls[i]=p.level(int64(len(data)))
    fs:=rsScan(nil,data,0,len(data)-rsWindow+1,0,&lvls[i],p.MaxFeat*2)
    fs=rsNorm(fs,lvls[i])
    if shape!="spread"{for k:=range fs{fs[k].h=0x3820000000000000|(fs[k].h&((1<<48)-1))}}
    rows+=len(fs);feats[i]=fs
   }
   if rows<200000{t.Fatal("posting control too small",rows)}
   ref:=newRSIndex(p,feats,lvls)
   for rep:=range 6{
    for step:=range 4{
     mode:=(rep+step)%4
     runtime.GC()
     var a,b runtime.MemStats;runtime.ReadMemStats(&a)
     c:=ma1947CPU(t);now:=time.Now()
     actual:=newRSIndex
     if mode!=0{actual=func(p rsParams,f [][]rsFeat,l []uint8)*rsIndex{return ma1947NewRSIndex(p,f,l,mode&2!=0,mode&1!=0)}}
     x:=actual(p,feats,lvls)
     cpu:=ma1947CPU(t)-c;wall:=time.Since(now)
     runtime.ReadMemStats(&b)
     if x.shift!=ref.shift||!slices.Equal(x.dir,ref.dir)||!slices.Equal(x.hs,ref.hs)||!slices.Equal(x.nodes,ref.nodes){t.Fatal("directory or posting order changed",mode)}
     if rep==0{
      for i:=0;i<count;i+=211{
       allow:=func(v int32)bool{return v%5!=2}
       a:=ref.rank(int32(i),16<<10,allow,[]int32{int32((i+4)%count)},nil)
       b:=x.rank(int32(i),16<<10,allow,[]int32{int32((i+4)%count)},nil)
       if !reflect.DeepEqual(a,b){t.Fatal("candidate scoring/order changed",mode,i)}
      }
     }
     t.Logf("MA1947 row source=%s shape=%s mode=%d rep=%d objects=%d postings=%d cpu_ns=%d wall_ns=%d alloc=%d index_payload=%d",filepath.Base(corpus),shape,mode,rep,count,rows,cpu,wall.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,x.Bytes())
    }
   }
  })
  }
 })
 }
}
