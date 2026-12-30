package main
import("bytes";"context";"crypto/sha256";"os";"path/filepath";"testing";"runtime";"time";"unsafe";"math/rand")
func TestBacklogNativeCBORCompact4167(t *testing.T){
 ctx:=context.Background()
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 orig,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4165_FIXTURES"),"sequence.cbor"));must(e)
 raw:=bytes.Repeat(orig,16); h:=sha256.Sum256(raw)
 l:=CBORWireLimits{SourceBytes:8<<20,ItemBytes:4<<20,ReadBytes:4<<20,Items:800000,Roots:4000,Depth:256}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 w,e:=s.fileTreeNew();must(e)
 op:=FileTreeOp{Op:"put",Path:"/sequence",Data:raw};must(w.Apply(&op));root,e:=w.Commit();must(e);must(w.Close())
 var v [2]*CBORWireView
 for _,i:=range []int{1,0}{
  runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
  now:=time.Now();v[i],e=s.fileTreeOpenCBORWireDirectory(ctx,root.Tree,root.Gen,"/sequence",root.Commitment(),h,int64(len(raw)),false,l,i==1);must(e)
  elapsed:=time.Since(now);runtime.GC();runtime.ReadMemStats(&b)
  q:=&v[i].directory
  backing:=uint64(cap(q.small))*uint64(unsafe.Sizeof(cborCompactWireItem{}))+uint64(cap(q.wide))*uint64(unsafe.Sizeof(CBORWireItem{}))
  t.Logf("repeated actual source cohort compact=%t items=%d roots=%d backing=%d totalAlloc=%d retainedDelta=%d elapsedNS=%d",i==1,v[i].Items(),v[i].Roots(),backing,b.TotalAlloc-a.TotalAlloc,int64(b.HeapAlloc)-int64(a.HeapAlloc),elapsed.Nanoseconds())
  defer v[i].Close()
 }
 if v[0].Items()!=16*43459 || v[0].Roots()!=16*133 || v[1].Items()!=v[0].Items() || v[1].Roots()!=v[0].Roots(){t.Fatal("counts")}
 if len(v[1].directory.wide)!=0||len(v[0].directory.small)!=0||unsafe.Sizeof(cborCompactWireItem{})>=unsafe.Sizeof(CBORWireItem{}){t.Fatal("representation")}
 for i:=0;i<v[0].Items();i++{a,e:=v[0].Info(i);must(e);b,e:=v[1].Info(i);must(e);if a!=b{t.Fatal(i,a,b)}}
 for i:=0;i<v[0].Roots();i++{a,e:=v[0].Root(i);must(e);b,e:=v[1].Root(i);must(e);if a!=b{t.Fatal("root",i)}}
 rng:=rand.New(rand.NewSource(4167))
 for j:=0;j<1024;j++{i:=rng.Intn(v[0].Items());q,e:=v[0].Info(i);must(e);off:=rng.Int63n(q.Size);n:=min(q.Size-off,64);a,e:=v[0].ReadItemRange(ctx,i,off,n);must(e);b,e:=v[1].ReadItemRange(ctx,i,off,n);must(e);if !bytes.Equal(a,b)||!bytes.Equal(b,raw[q.Offset+off:q.Offset+off+n]){t.Fatal("range",i)}}
}
