//go:build linux

package main

import (
 "cmp"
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
func ma1954CPU(t *testing.T)int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{t.Fatal(e)}
 return r.Utime.Nano()+r.Stime.Nano()
}
func TestMA1954ExactBoundedRank(t *testing.T){
 p:=rsDefaultParams()
 for _,file:=range strings.Split(os.Getenv("MA1954_CORPORA"),":"){
 t.Run(filepath.Base(file),func(t *testing.T){
  b,e:=os.ReadFile(file);if e!=nil{t.Fatal(e)}
  for _,shape:=range []string{"source-locality","wide-competition"}{
  t.Run(shape,func(t *testing.T){
   const n=1536
   const sz=32<<10
   feats:=make([][]rsFeat,n);lvl:=make([]uint8,n)
   for i:=range n{
    base:=(i/6*60187+(i%6)*1319)%(len(b)-sz)
    block:=b[base:base+sz]
    if shape=="wide-competition"&&i%2==0{
     clone:=slices.Clone(block)
     copy(clone[18<<10:22<<10],b[57:57+(4<<10)])
     block=clone
    }
    lvl[i]=p.level(int64(len(block)))
    fs:=rsScan(nil,block,0,len(block)-rsWindow+1,0,&lvl[i],p.MaxFeat*2)
    feats[i]=rsNorm(fs,lvl[i])
   }
   x:=newRSIndex(p,feats,lvl)
   const queries=96
   want:=make([][]rsCand,queries)
   shares:=make([][]int32,queries)
   extras:=make([][]int32,queries)
   positions:=make([]int32,queries)
   keep:=func(v int32)bool{return v%7!=0}
   for i:=range want{
    v:=int32((i*71+17)%n)
    shares[i]=make([]int32,len(feats[v]))
    for j:=range shares[i]{shares[i][j]=1+int32((i+17*j)%9)}
    extras[i]=[]int32{(v+1)%n,(v+2)%n}
    positions[i]=v
    want[i]=x.rank(v,sz,keep,extras[i],shares[i])
   }
   for rep:=range 4{
    for step:=range 5{
     mode:=(rep+step)%5
     runtime.GC()
     var a,b runtime.MemStats;runtime.ReadMemStats(&a)
     c:=ma1954CPU(t);now:=time.Now()
     result:=make([][]rsCand,queries)
     for i,v:=range positions{
      if mode==0{result[i]=x.rank(v,sz,keep,extras[i],shares[i])}else{
       candidate:=[]int{0,1,2,4,7}[mode]
       result[i]=x.ma1954Rank(v,sz,keep,extras[i],shares[i],candidate)
      }
     }
     cpu:=ma1954CPU(t)-c;wall:=time.Since(now);runtime.ReadMemStats(&b)
     if !reflect.DeepEqual(result,want){t.Fatal("ordered candidate coverage changed",mode)}
     t.Logf("MA1954 row corpus=%s shape=%s mode=%d rep=%d targets=%d cpu_ns=%d wall_ns=%d alloc=%d",filepath.Base(file),shape,mode,rep,queries,cpu,wall.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
    }
   }
  })
  }
 })
 }
}
func TestMA1954TopTies(t *testing.T){
 for _,n:=range []int{3,16,97,4096}{
  for _,k:=range []int{1,4,13,24}{
   for _,cut:=range []int32{0,2,5}{
    m:=make(map[int32]int64,n)
    var exact []ma1954Score
    keep:=func(u int32)bool{return u%11<cut}
    for u:=range n{
     score:=int64((u*113+7)%91)
     m[int32(u)]=score
     if keep(int32(u)){exact=append(exact,ma1954Score{int32(u),score})}
    }
    slices.SortFunc(exact,func(a,b ma1954Score)int{return cmp.Or(cmp.Compare(b.score,a.score),cmp.Compare(a.u,b.u))})
    exact=exact[:min(k,len(exact))]
    got:=ma1954Top(m,k,keep)
    if len(got)!=len(exact){t.Fatal("top size changed",n,k,cut)}
    for i,v:=range got{if v!=exact[i].u{t.Fatal("top tie result changed",n,k,cut,i)}}
   }
  }
 }
}
