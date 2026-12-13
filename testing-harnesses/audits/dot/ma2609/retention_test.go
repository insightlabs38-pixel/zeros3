package main

import(
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA2609IndexedWholeHeap(t *testing.T){
 var f wholeFar
 for rep:=range 100_000{
  f.set(wholeFarEnt{int32(rep+1),4})
  if len(f.rows)!=1||f.rows[0].next!=int32(rep+1){t.Fatal("old nodes retained",rep)}
 }
 f.set(wholeFarEnt{1,9});f.set(wholeFarEnt{2,2})
 f.drop(4)
 if x:=f.pop();x.c!=2{t.Fatal(x)}
 if x:=f.pop();x.c!=9||len(f.at)!=0{t.Fatal(x)}
}
func TestMA2609WholePlannerComparison(t *testing.T){
 for _,shape:=range []string{"identical","skew","no-repeat"}{
  size:=64*4096
  if shape!="no-repeat"{size=4096}
  tbl:=&digestTable{lens:make([]int64,size)}
  for i:=range tbl.lens{tbl.lens[i]=65536+int64((i&7)*1024)}
  ms:=make([]wholeMember,64)
  g:=make([]int32,len(ms))
  for i:=range ms{
   g[i]=int32(i)
   for j:=range 4096 {
    k:=j
    if shape=="skew"{k=(j+13*i)&4095}
    if shape=="no-repeat"{k=i*4096+j}
    ms[i].refs=append(ms[i].refs,uint32(k))
   }
  }
  gs:=[][]int32{g}
  for _,budget:=range []int64{0,256<<10,64<<20}{
   for rep:=range 4{for j:=range 3{
    arm:=(rep+j)%3;fn:=stockPlanWholeGroups;if arm==2{fn=planWholeGroups}
    scratch:=make([]int32,size);for i:=range scratch{scratch[i]=-1}
    var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a)
    start:=time.Now();p:=fn(tbl,ms,gs,budget,scratch);wall:=time.Since(start);runtime.ReadMemStats(&b)
    want:=stockPlanWholeGroups(tbl,ms,gs,budget,scratch)
    if !reflect.DeepEqual(p,want){t.Fatal("plan changed",shape,budget,arm)}
    for _,v:=range scratch{if v != -1{t.Fatal("retained scratch entry")}}
    t.Logf("MA2609 shape=%s budget=%d rep=%d arm=%d refs=%d reads=%d peak=%d ns=%d alloc=%d",shape,budget,rep,arm,len(p.seqR),len(p.reads),p.peak,wall.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
   }}
  }
 }
}

func TestMA2609FinitePlans(t *testing.T) {
 tbl:=&digestTable{lens:[]int64{1,3,5}}
 cases:=0
 var walk func([]uint32,int)
 walk=func(seq []uint32,remain int) {
  var ms []wholeMember
  var gs [][]int32
  if len(seq)!=0 {ms=[]wholeMember{{refs:seq}};gs=[][]int32{{0}}}
  for _,cap:=range []int64{0,1,2,4,6,9}{
   lhs:=stockPlanWholeGroups(tbl,ms,gs,cap,[]int32{-1,-1,-1})
   rhs:=planWholeGroups(tbl,ms,gs,cap,[]int32{-1,-1,-1})
   cases++
   if !reflect.DeepEqual(lhs,rhs){t.Fatalf("sequence %v cap %d changed plan",seq,cap)}
  }
  if remain!=0 {for i:=range uint32(3){walk(append(seq,i),remain-1)}}
 }
 walk(nil,8)
 if cases!=59046{t.Fatal(cases)}
 t.Logf("MA2609 exhaustive=%d",cases)
}
