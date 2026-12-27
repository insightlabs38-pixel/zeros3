package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "runtime"
 "slices"
 "sync"
 "testing"
 "time"
)
type hadRow2332 struct{sha [32]byte;n int64}
func TestBacklogExactOwnIndex2332(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 hold:=s.maintRun.hold();defer hold();done:=s.beginOp();defer done()
 sink:=s.newComponentSink();defer sink.Abort()
 var all []hadRow2332
 for i:=0;i<16512;i++{n:=256+i%512;at:=i*7919%(len(raw)-n);p:=append(bytes.Clone(raw[at:at+n]),[]byte(fmt.Sprintf("sample-%d",i))...);h:=sha256.Sum256(p);must(sink.add(h,p));all=append(all,hadRow2332{h,int64(len(p))})}
 must(sink.Flush())
 for i:=range all{if i%127!=0{continue};p,e:=s.casRead(all[i].sha);must(e);if sha256.Sum256(p)!=all[i].sha||int64(len(p))!=all[i].n{t.Fatal("actual verified native component")}}
 measure:=func()uint64{runtime.GC();runtime.GC();var m runtime.MemStats;runtime.ReadMemStats(&m);return m.HeapAlloc}
 for _,n:=range []int{1024,16384}{
  stockID:=&owner{id:"owned-reference-"+fmt.Sprint(n)}
  // Input roster allocation excluded from both representation live deltas.
  known:=map[[32]byte]int64{};for _,r:=range all[:n]{known[r.sha]=r.n}
  before:=measure();start:=time.Now();s.ownGot(stockID,known);stockBuild:=time.Since(start);middle:=measure()
  beforeFlat:=measure();start=time.Now();flat:=slices.Clone(all[:n]);slices.SortFunc(flat,func(a,b hadRow2332)int{return bytes.Compare(a.sha[:],b.sha[:])});flatBuild:=time.Since(start);afterFlat:=measure()
  delta:=map[[32]byte]int64{};var queryMu sync.Mutex
  hit:=func(h [32]byte,n int64)bool{queryMu.Lock();defer queryMu.Unlock();if v,ok:=delta[h];ok{return v==n};i,ok:=slices.BinarySearchFunc(flat,h,func(a hadRow2332,b [32]byte)int{return bytes.Compare(a.sha[:],b[:])});return ok&&flat[i].n==n}
  updates:=map[[32]byte]int64{};for _,r:=range all[n:n+128]{updates[r.sha]=r.n;delta[r.sha]=r.n};s.ownGot(stockID,updates)
  type query struct{h [32]byte;n int64}
  qs:=make([]query,16384);for j:=range qs{a:=all[(j*97)%(n+128)];qs[j]=query{a.sha,a.n};if j%5==0{qs[j].n++};if j%7==0{qs[j].h=sha256.Sum256([]byte(fmt.Sprintf("not-in-sample-%d",j)))}}
  for _,q:=range qs{if s.ownHadIt(stockID,q.h,q.n)!=hit(q.h,q.n){t.Fatal("exact local membership")}}
  for rep:=0;rep<3;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;start:=time.Now();found:=0
   for _,q:=range qs{var ok bool;if arm==0{ok=s.ownHadIt(stockID,q.h,q.n)}else{ok=hit(q.h,q.n)};if ok{found++}}
   t.Logf("actual_members=%d arm=%d rep=%d queries=%d hits=%d query_wall=%s stock_build=%s flat_build=%s stock_live_delta=%d flat_live_delta=%d flat_lower_bytes=%d overlay=%d",n,arm,rep,len(qs),found,time.Since(start),stockBuild,flatBuild,int64(middle)-int64(before),int64(afterFlat)-int64(beforeFlat),len(flat)*40,len(delta))
  }}
  runtime.KeepAlive(known);runtime.KeepAlive(flat)
 }
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
