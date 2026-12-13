package main

import(
 "fmt"
 "log"
 "os"
)
func held748(t *digestTable,p *wholePlan)(reused,peak,largest int,peakBytes int64){
 left:=append([]int32(nil),p.uses...)
 seen:=make([]bool,len(p.reads))
 var occupied int
 var bytes int64
 for _,id:=range p.seqR{
  r:=int(id);n:=p.uses[r]
  if left[r]<=0{log.Fatal("scheduled more uses than declared")}
  size:=t.lens[p.reads[r]]
  if !seen[r]{
   seen[r]=true
   largest=max(largest,int(n))
   if n>1{reused++;occupied++;bytes+=size;peak=max(peak,occupied);peakBytes=max(peakBytes,bytes)}
  }
  left[r]--
  if left[r]==0&&n>1{occupied--;bytes-=size}
  if occupied<0||bytes<0{log.Fatal("retained data underflow")}
 }
 if occupied!=0||bytes!=0{log.Fatal("retained data not released")}
 for i,v:=range left{if v!=0||!seen[i]{log.Fatal("incomplete coverage",i)}}
 return reused,peak,largest,peakBytes
}
func main(){
 if len(os.Args)!=2{log.Fatal("expected scanner mode")}
 mode:=os.Args[1]
 var curl []string
 for i:=19;i<=24;i++{curl=append(curl,fmt.Sprintf("lr737/tmp/curl-%d-%s.refs",i,mode))}
 cm:=[]string{fmt.Sprintf("lr735/tmp/cmake-4.3.5-%s.refs",mode),fmt.Sprintf("lr735/tmp/cmake-4.3.6-%s.refs",mode)}
 for _,scope:=range []scope747{
  {"curl-six",curl,1,false},{"cmake-pair",cm,1,false},
  {"curl-aliases",curl,24,false},
  {"curl-shards",curl,96,true},{"cmake-shards",cm,96,true},
 }{
  t,m:=build747(scope)
  for _,cap:=range []int64{0,256<<10,4<<20,64<<20}{
   plan:=planWhole(t,m,make([]packLoc,len(m)),cap)
   reused,held,maxUses,data:=held748(t,plan)
   // Metadata estimate only: published default test uses eight workers.
   // The repeated-use counter still has a 4-byte entry per known read;
   // it exists in both paths. Pessimistically price a map entry at
   // 256 bytes here rather than equating logical slots with Go heap use.
   const ring=16*41
   dense:=len(plan.reads)*41
   estimate:=ring+held*256
   fmt.Printf("LR748 lane=%s-%s cap=%d roots=%d reads=%d reused=%d held=%d maxuses=%d held-data=%d old=%d estimated-hybrid=%d\n",
    scope.name,mode,cap,len(m),len(plan.reads),reused,held,maxUses,data,dense,estimate)
  }
 }
}
