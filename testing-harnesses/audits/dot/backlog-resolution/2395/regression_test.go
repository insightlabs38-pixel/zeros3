package main
import("bytes";"crypto/sha256";"fmt";"math/rand";"os";"runtime";"slices";"testing";"time")
var routeSink2395 []int
func TestBacklogWideNativeStateRoute2395(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!="83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d"{t.Fatal("owner")}
 type interval struct{lo,hi []byte}
 for _,n:=range []int{16384,131072}{
  w:=newStateRunWriter();for i:=range n{k:=stateWindowKey(int64(i)*1000-50000,[]byte(fmt.Sprintf("key-%06d",i)));at:=(i*7919)%(len(raw)-512);must(w.add(k,raw[at:at+512]))}
  b,r:=w.finish();ix,e:=parseStateRunIndex(r,b[r.IndexAt:]);must(e);if len(ix.blocks)<1000&&n==131072{t.Fatal("wide actual native index")}
  stock:=func(q interval)[]int{m:=map[int][][]byte{};for i:=range ix.blocks{last:=[]byte{0xff};if i+1<len(ix.blocks){last=ix.blocks[i+1].first};if bytes.Compare(last,q.lo)>0&&bytes.Compare(ix.blocks[i].first,q.hi)<0{m[i]=nil}};out:=make([]int,0,len(m));for i:=range m{out=append(out,i)};slices.Sort(out);return out}
  cand:=func(q interval)[]int{first:=max(0,ix.blockOf(q.lo));end,_:=slices.BinarySearchFunc(ix.blocks,q.hi,func(b stateBlockRef,k []byte)int{return bytes.Compare(b.first,k)});out:=make([]int,0,max(0,end-first));for i:=first;i<end;i++{out=append(out,i)};return out}
  rng:=rand.New(rand.NewSource(2395));qs:=map[string][]interval{}
  for i:=range 256{at:=rng.Intn(n);for _,lane:=range []struct{name string;width int}{{"narrow",4},{"mid",256},{"wide",4096}}{q:=interval{stateWindowKey(int64(at)*1000-50000,nil),stateWindowKey(int64(at+lane.width)*1000-50000,nil)};qs[lane.name]=append(qs[lane.name],q)}}
  for range 16{qs["whole"]=append(qs["whole"],interval{[]byte{'w'},[]byte{'x'}})}
  for _,q:=range []interval{{[]byte{'k'},[]byte{'w'}},{[]byte{'x'},[]byte{'w'}},{ix.blocks[0].first,ix.blocks[0].first},{ix.blocks[len(ix.blocks)-1].first,[]byte{'x'}}}{if !slices.Equal(stock(q),cand(q)){t.Fatal("exact bounds")}}
  for _,lane:=range []string{"narrow","mid","wide","whole"}{
   list:=qs[lane];var total int
   for _,q:=range list{a,c:=stock(q),cand(q);if !slices.Equal(a,c){t.Fatal("exact route",lane)};total+=len(a)}
   // Native selected-block meaning checked for a bounded real subset.
   for _,q:=range list[:min(8,len(list))]{var aa,cc [32]byte;for arm:=0;arm<2;arm++{h:=sha256.New();var route []int;if arm==0{route=stock(q)}else{route=cand(q)};for _,i:=range route{br:=ix.blocks[i];p:=b[br.off:br.off+br.size];if sha256.Sum256(p)!=br.sum{t.Fatal("native block proof")};must(stateBlockEntries(p,func(k,v []byte)error{if bytes.Compare(k,q.lo)>=0&&bytes.Compare(k,q.hi)<0{h.Write(k);h.Write(v)};return nil}))};if arm==0{aa=[32]byte(h.Sum(nil))}else{cc=[32]byte(h.Sum(nil))}};if aa!=cc{t.Fatal("exact selected native rows")}}
   for rep:=0;rep<3;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;runtime.GC();var a,c runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now();var count int
    for range 4{for _,q:=range list{if arm==0{routeSink2395=stock(q)}else{routeSink2395=cand(q)};count+=len(routeSink2395)}}
    elapsed:=time.Since(start);runtime.ReadMemStats(&c);if count!=total*4{t.Fatal("timed exact coverage")};t.Logf("rows=%d blocks=%d lane=%s arm=%d rep=%d queries=%d selected=%d alloc=%d wall=%s",n,len(ix.blocks),lane,arm,rep,len(list)*4,count,c.TotalAlloc-a.TotalAlloc,elapsed)
   }}
  }
 }
}
