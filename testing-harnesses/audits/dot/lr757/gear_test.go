package main
import("compress/gzip";"crypto/sha256";"encoding/binary";"io";"os";"runtime";"slices";"sync";"testing";"time")
type gearStripe struct{strict,loose []int; saturated bool}
func rollCandidates757(d []byte,lo,hi,cap int)gearStripe{
 var h uint64
 for i:=max(0,lo-cdcMaskLookback);i<lo;i++{h=h<<1+gearTable[d[i]]}
 var q gearStripe
 for i:=lo;i<hi;i++{
  h=h<<1+gearTable[d[i]]
  if h&cdcMaskL!=0{continue}
  if len(q.loose)==cap{q.saturated=true;return q}
  q.loose=append(q.loose,i+1)
  if h&cdcMaskS==0{q.strict=append(q.strict,i+1)}
 }
 return q
}
func baseline757(d []byte)[]int{
 var ends []int
 for s:=0;s<len(d);{
  n:=findCDCBoundary(d[s:]);if n<=0{panic("zero chunk")};s+=n;ends=append(ends,s)
 }
 return ends
}
func candidate757(d []byte,workers,span,cap int)([]int,int,bool){
 if len(d)==0{return nil,0,false}
 stripes:=make([]gearStripe,(len(d)+span-1)/span)
 work:=make(chan int)
 var wg sync.WaitGroup
 for range min(workers,len(stripes)){
  wg.Add(1);go func(){
   defer wg.Done()
   for slot:=range work{
    lo:=span*slot;stripes[slot]=rollCandidates757(d,lo,min(lo+span,len(d)),cap)
   }
  }()
 }
 for i:=range stripes{work<-i};close(work);wg.Wait()
 count:=0
 var loose,strict []int
 for _,s:=range stripes{
  if s.saturated{return baseline757(d),count,true}
  count+=len(s.loose);loose=append(loose,s.loose...);strict=append(strict,s.strict...)
 }
 var ends []int
 from,si,li:=0,0,0
 for from<len(d){
  end:=min(len(d),from+cdcMaxChunkSize)
  first,late:=from+cdcMinChunkSize,from+cdcTargetChunkSize
  if first<=end{
   for si<len(strict)&&strict[si]<first{si++}
   if si<len(strict)&&strict[si]<late&&strict[si]<=end{end=strict[si]}else{
    for li<len(loose)&&loose[li]<late{li++}
    if li<len(loose)&&loose[li]<=end{end=loose[li]}
   }
  }
  ends=append(ends,end);from=end
 }
 return ends,count,false
}
func sums757(d []byte,c []int)[32]byte{
 h:=sha256.New();var row [8]byte;last:=0
 for _,n:=range c{
  binary.LittleEndian.PutUint64(row[:],uint64(n-last));h.Write(row[:])
  dsum:=sha256.Sum256(d[last:n]);h.Write(dsum[:]);last=n
 }
 return [32]byte(h.Sum(nil))
}
func TestLR757Edges(t *testing.T){
 seed:=uint64(521)
 p:=make([]byte,3*cdcMaxChunkSize+1025)
 for i:=range p{seed=seed*6364136223846793005+1;p[i]=byte(seed>>56)}
 for _,n:=range []int{0,1,15,16,cdcMinChunkSize-1,cdcMinChunkSize,cdcTargetChunkSize-1,cdcTargetChunkSize,cdcMaxChunkSize-1,cdcMaxChunkSize,len(p)}{
  a:=baseline757(p[:n])
  for _,span:=range []int{17,1023,65536}{
   got,_,_:=candidate757(p[:n],2,span,4096)
   if !slices.Equal(a,got){t.Fatal("edges changed",n,span)}
  }
 }
 want:=baseline757(p)
 got,_,dense:=candidate757(p,2,1<<20,0)
 if !dense||!slices.Equal(want,got){t.Fatal("fallback plan changes exact cuts")}
}
func TestLR757NativeCorpora(t *testing.T){
 f,e:=os.Open(os.Getenv("LR757_FIXTURE"));if e!=nil{t.Fatal(e)};defer f.Close()
 z,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer z.Close()
 d,e:=io.ReadAll(io.LimitReader(z,128<<20));if e!=nil||len(d)>=128<<20{t.Fatal("fixture input out of bounds",e)}
 want:=baseline757(d)
 proof:=sums757(d,want)
 for rep:=range 3{
  for q:=range 5{
   arm:=(q+rep)%5
   var a,b runtime.MemStats
   runtime.GC();runtime.ReadMemStats(&a);started:=time.Now()
   var got []int;points:=0
   if arm<2{got=baseline757(d)}else{
    var dense bool;got,points,dense=candidate757(d,1<<(arm-2),1<<20,4096)
    if dense{t.Fatal("unexpected exact fallback on real corpus")}
   }
   elapsed:=time.Since(started);runtime.ReadMemStats(&b)
   if !slices.Equal(want,got)||proof!=sums757(d,got){t.Fatal("real boundary or SHA changed")}
   t.Logf("LR757 rep=%d arm=%d logical=%d cuts=%d candidates=%d elapsed_ns=%d alloc=%d digest=%x",rep,arm,len(d),len(got),points,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,proof)
  }
 }
}
