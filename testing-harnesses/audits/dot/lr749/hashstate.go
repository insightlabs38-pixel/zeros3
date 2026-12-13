package main

import(
 "fmt"
 "log"
 "os"
 "slices"
)
type pooled749 struct{ total,reused,sumWorkerPeaks,maxWorkerPeak,finalIdle int }
func pool749(p *wholePlan,ms []wholeMember,workers,cap int)pooled749{
 states:=make([]int,len(ms))
 active,free,peak:=make([]int,workers),make([]int,workers),make([]int,workers)
 var out pooled749
 for _,v:=range p.seqM{
  j:=int(v);w:=j%workers
  if states[j]==0{
   active[w]++
   peak[w]=max(active[w],peak[w])
   if free[w]>0{free[w]--;out.reused++}else{out.total++}
  }
  states[j]++
  if states[j]==len(ms[j].refs){
   active[w]--
   if free[w]<cap{free[w]++}
  }else if states[j]>len(ms[j].refs){
   log.Fatal("duplicate member reference")
  }
 }
 for i,n:=range states{if n!=len(ms[i].refs){log.Fatal("missing member refs",i)}}
 for w:=range active{
  if active[w]!=0{log.Fatal("open member state")}
  out.sumWorkerPeaks+=peak[w]
  out.maxWorkerPeak=max(out.maxWorkerPeak,peak[w])
  out.finalIdle+=free[w]
 }
 if out.total+out.reused!=len(ms)||out.finalIdle>workers*cap{log.Fatal("allocation accounting changed")}
 return out
}
func main(){
 if len(os.Args)!=2{log.Fatal("expected scanner mode")}
 mode:=os.Args[1]
 var c []string
 for i:=19;i<=24;i++{c=append(c,fmt.Sprintf("lr737/tmp/curl-%d-%s.refs",i,mode))}
 cm:=[]string{fmt.Sprintf("lr735/tmp/cmake-4.3.5-%s.refs",mode),fmt.Sprintf("lr735/tmp/cmake-4.3.6-%s.refs",mode)}
 for _,scope:=range []scope747{
  {"curl-six",c,1,false},{"cmake-pair",cm,1,false},{"curl-aliases",c,24,false},
  {"curl-shards",c,96,true},{"cmake-shards",cm,96,true},
 }{
  t,m:=build747(scope)
  at:=make([]packLoc,len(m))
  p:=planWhole(t,m,at,64<<20)
  p0:=planWhole(t,m,at,0)
  if !slices.Equal(p.seqM,p0.seqM){log.Fatal("reuse cap changed worker task order")}
  for _,w:=range []int{1,2,8,16}{
   for _,cap:=range []int{0,1,4,16}{
    r:=pool749(p,m,w,cap)
    fmt.Printf("LR749 lane=%s-%s roots=%d workers=%d free-cap=%d alloc=%d reuse=%d sum-peaks=%d max-worker=%d final-idle=%d\n",
     scope.name,mode,len(m),w,cap,r.total,r.reused,r.sumWorkerPeaks,r.maxWorkerPeak,r.finalIdle)
   }
  }
 }
}
