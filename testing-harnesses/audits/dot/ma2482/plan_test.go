package main
import("reflect";"testing")
func sampledSyncHint(xs []syncChunkDescriptor) int {
 n:=len(xs)
 if n<8192{return n}
 const samples=64
 seen:=make(map[string]struct{},samples)
 // Perturb proportional sample positions within each stratum so common
 // periodic repeats do not always land on one boundary.
 q:=n/samples
 var state uint32=0x9e3779b9
 for k:=range samples {
  state^=state<<13;state^=state>>17;state^=state<<5
  i:=k*q+int(state%uint32(q))
  seen[xs[i].SHA256]=struct{}{}
 }
 if len(seen)<=24{return 4096}
 return n
}
func ma2482Plan(x []syncChunkDescriptor,n int64,variant int) leanPlan{
 if variant<2{return lr739Remote(x,n)}
 p:=leanPlan{ordered:x,total:n}
 if p.ordered==nil{p.ordered=[]syncChunkDescriptor{}}
 hint:=len(x)
 switch variant{case 2,4:hint=min(4096,hint);default:hint=sampledSyncHint(x)}
 cut:=len(x)/16
 seen:=make(map[string]struct{},hint)
 for i,c:=range x {
  if variant==4&&len(x)>=8192&&i==cut&&len(seen)*4>i*3{
   expanded:=make(map[string]struct{},len(x))
   for k:=range seen{expanded[k]=struct{}{}}
   seen=expanded
  }
  if _,ok:=seen[c.SHA256];ok{continue}
  seen[c.SHA256]=struct{}{}
  p.unique=append(p.unique,c)
 }
 return p
}
func ma2482Input(shape string)([]syncChunkDescriptor,int64){
 sizes:=131072
 if shape=="release"{sizes=0}
 d,_,n:=lr739Data(shape,sizes)
 if shape=="late"||shape=="periodic"||shape=="sample-bias"{
  pattern:=d[:17]
  if shape=="late"{
   for i:=range len(d)*3/4{d[i]=pattern[i%len(pattern)]}
  }else if shape=="periodic"{
   for i:=range d{if i%2==0{d[i]=pattern[i%len(pattern)]}}
  }else{
   // Diagnostic blind spots: usually unique, but a deterministic sample
   // can encounter only periodic repeated metadata.
   var state uint32=0x9e3779b9
   for k:=range 64{
    state^=state<<13;state^=state>>17;state^=state<<5
    q:=len(d)/64;i:=k*q+int(state%uint32(q));d[i]=pattern[k%len(pattern)]
   }
  }
  n=0;for _,item:=range d{n+=item.Length}
 }
 return d,n
}
func TestMA2482Exact(t *testing.T) {
 for _,shape:=range []string{"unique","repeat","late","periodic","release","sample-bias"}{
  x,n:=ma2482Input(shape);want:=lr739Remote(x,n)
  for variant:=2;variant<5;variant++{
   if got:=ma2482Plan(x,n,variant);!reflect.DeepEqual(got,want){t.Fatal("plan differs",shape,variant)}
  }
 }
}
func TestMA2482PairedHints(t *testing.T){
 for _,shape:=range []string{"unique","repeat","late","periodic","release","sample-bias"}{
  x,n:=ma2482Input(shape)
  for rep:=range 4{for j:=range 5{
   arm:=(rep+j)%5
   r:=testing.Benchmark(func(b *testing.B){b.ReportAllocs();for b.Loop(){lr739Sink=ma2482Plan(x,n,arm)}})
   t.Logf("MA2482 row shape=%s refs=%d sampled=%d total_unique=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",shape,len(x),sampledSyncHint(x),len(lr739Sink.unique),rep,arm,r.NsPerOp(),r.AllocedBytesPerOp(),r.AllocsPerOp())
  }}
 }
}
