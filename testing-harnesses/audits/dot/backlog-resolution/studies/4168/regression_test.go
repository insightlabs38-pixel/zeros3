package main
import("bytes";"context";"crypto/sha256";"os";"path/filepath";"testing";"runtime";"time";"unsafe";"math/rand")
func TestBacklogNativeCBORRoots4168(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 orig,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4165_FIXTURES"),"sequence.cbor"));must(e)
 raw:=bytes.Repeat(orig,16);h:=sha256.Sum256(raw)
 l:=CBORWireLimits{SourceBytes:8<<20,ItemBytes:4<<20,ReadBytes:4<<20,Items:800000,Roots:4000,Depth:256}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 w,e:=s.fileTreeNew();must(e)
 for p,b:=range map[string][]byte{"/sequence":raw,"/bad":{0x01,0xbf,0x61,0x61,0xff},"/two":{1,2},"/empty":nil}{op:=FileTreeOp{Op:"put",Path:p,Data:b};must(w.Apply(&op))}
 root,e:=w.Commit();must(e);must(w.Close())
 runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
 start:=time.Now();small,e:=s.FileTreeOpenCBORSequenceRoots(ctx,root.Tree,root.Gen,"/sequence",root.Commitment(),h,int64(len(raw)),false,l);must(e);elapsed:=time.Since(start);runtime.GC();runtime.ReadMemStats(&b)
 t.Logf("repeat actual roots-only roots=%d backing=%d directoryAllocation=%d retainedDelta=%d elapsedNS=%d",small.Roots(),uint64(cap(small.view.items))*uint64(unsafe.Sizeof(CBORWireItem{})),b.TotalAlloc-a.TotalAlloc,int64(b.HeapAlloc)-int64(a.HeapAlloc),elapsed.Nanoseconds());defer small.Close()
 runtime.GC();runtime.ReadMemStats(&a)
 start=time.Now();full,e:=s.FileTreeOpenCBORWire(ctx,root.Tree,root.Gen,"/sequence",root.Commitment(),h,int64(len(raw)),false,l);must(e);elapsed=time.Since(start);runtime.GC();runtime.ReadMemStats(&b)
 t.Logf("repeat actual full roots=%d backing=%d directoryAllocation=%d retainedDelta=%d elapsedNS=%d",full.Roots(),uint64(cap(full.items))*uint64(unsafe.Sizeof(CBORWireItem{})),b.TotalAlloc-a.TotalAlloc,int64(b.HeapAlloc)-int64(a.HeapAlloc),elapsed.Nanoseconds());defer full.Close()
 if small.Roots()!=16*133 || small.Roots()!=full.Roots(){t.Fatal("counts")}
 for i:=0;i<small.Roots();i++{id,e:=full.Root(i);must(e);q,e:=full.Info(id);must(e);r,e:=small.Info(i);must(e);want:=CBORWireRootInfo{q.Offset,q.Size,q.HeadBytes,q.Major,q.Additional,q.Argument,q.Indefinite,q.SubtreeEnd-id};if r!=want{t.Fatal(i,r,want)}
  p,e:=small.ReadRoot(ctx,i);must(e);if !bytes.Equal(p,raw[q.Offset:q.Offset+q.Size]){t.Fatal("full root",i)}}
 rng:=rand.New(rand.NewSource(4168))
 for j:=0;j<1024;j++{i:=rng.Intn(small.Roots());q,e:=small.Info(i);must(e);off:=rng.Int63n(q.Size);n:=min(q.Size-off,128);v,e:=small.ReadRootRange(ctx,i,off,n);must(e);if !bytes.Equal(v,raw[q.Offset+off:q.Offset+off+n]){t.Fatal("selected",i)}}
 for _,tc:=range []struct{p string;raw []byte;single bool;items int}{{"/bad",[]byte{1,0xbf,0x61,0x61,0xff},false,10},{"/two",[]byte{1,2},false,1},{"/two",[]byte{1,2},true,10},{"/empty",nil,true,10}}{lim:=l;lim.Items=tc.items;if v,e:=s.FileTreeOpenCBORSequenceRoots(ctx,root.Tree,root.Gen,tc.p,root.Commitment(),sha256.Sum256(tc.raw),int64(len(tc.raw)),tc.single,lim);e==nil{v.Close();t.Fatal("accepted invalid sequence",tc)}}
 if v,e:=s.FileTreeOpenCBORSequenceRoots(ctx,root.Tree,root.Gen,"/empty",root.Commitment(),sha256.Sum256(nil),0,false,l);e!=nil||v.Roots()!=0{t.Fatal("empty sequence",e)}else{must(v.Close())}
 must(small.Close());if _,e:=small.ReadRoot(ctx,0);e==nil{t.Fatal("closed")}
}
