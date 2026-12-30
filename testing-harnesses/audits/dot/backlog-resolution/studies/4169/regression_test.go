package main
import("bytes";"context";"crypto/sha256";"encoding/binary";"os";"path/filepath";"testing";"runtime";"time";"math/rand")
func TestBacklogNativeCBORRootDepth4169(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 orig,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4165_FIXTURES"),"sequence.cbor"));must(e)
 // The existing externally derived sequence roots are wrapped in one array.
 // This is controlled composition, not an independently acquired giant item.
 raw:=binary.BigEndian.AppendUint16([]byte{0x99},16*133);raw=append(raw,bytes.Repeat(orig,16)...)
 h:=sha256.Sum256(raw)
 l:=CBORWireLimits{SourceBytes:8<<20,ItemBytes:4<<20,ReadBytes:4<<20,Items:800000,Roots:4000,Depth:256}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 w,e:=s.fileTreeNew();must(e)
 for p,b:=range map[string][]byte{"/one":raw,"/nested":append(bytes.Repeat([]byte{0x81},255),1),"/wide":append([]byte{0x9f},append(bytes.Repeat([]byte{1},100000),0xff)...),"/bad":{0x9f,0x81,0xff}}{op:=FileTreeOp{Op:"put",Path:p,Data:b};must(w.Apply(&op))}
 root,e:=w.Commit();must(e);must(w.Close())
 runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
 start:=time.Now();small,e:=s.FileTreeOpenCBORSequenceRoots(ctx,root.Tree,root.Gen,"/one",root.Commitment(),h,int64(len(raw)),true,l);must(e);elapsed:=time.Since(start);runtime.GC();runtime.ReadMemStats(&b)
 t.Logf("controlled one large root root-only items=%d totalAlloc=%d retainedDelta=%d elapsedNS=%d",16*43459+1,b.TotalAlloc-a.TotalAlloc,int64(b.HeapAlloc)-int64(a.HeapAlloc),elapsed.Nanoseconds());defer small.Close()
 q,e:=small.Info(0);must(e);if q.Items!=16*43459+1||q.Size!=int64(len(raw))||q.Argument!=16*133||q.Major!=4||small.Roots()!=1{t.Fatal(q)}
 rng:=rand.New(rand.NewSource(4169))
 for j:=0;j<1024;j++{off:=rng.Int63n(q.Size);n:=min(q.Size-off,1024);v,e:=small.ReadRootRange(ctx,0,off,n);must(e);if !bytes.Equal(v,raw[off:off+n]){t.Fatal("range",j)}}
 all,e:=small.ReadRoot(ctx,0);must(e);if !bytes.Equal(all,raw){t.Fatal("root")}
 for _,tc:=range []struct{p string;raw []byte;items int}{{"/nested",append(bytes.Repeat([]byte{0x81},255),1),256},{"/wide",append([]byte{0x9f},append(bytes.Repeat([]byte{1},100000),0xff)...),100001}}{
  v,e:=s.FileTreeOpenCBORSequenceRoots(ctx,root.Tree,root.Gen,tc.p,root.Commitment(),sha256.Sum256(tc.raw),int64(len(tc.raw)),true,l);must(e);q,e:=v.Info(0);must(e);if q.Items!=tc.items||q.Size!=int64(len(tc.raw)){t.Fatal(tc.p,q)};must(v.Close())
  lim:=l;lim.Items=tc.items-1;if v,e:=s.FileTreeOpenCBORSequenceRoots(ctx,root.Tree,root.Gen,tc.p,root.Commitment(),sha256.Sum256(tc.raw),int64(len(tc.raw)),true,lim);e==nil{v.Close();t.Fatal("global limit",tc.p)}
 }
 bad:=[]byte{0x9f,0x81,0xff};if v,e:=s.FileTreeOpenCBORSequenceRoots(ctx,root.Tree,root.Gen,"/bad",root.Commitment(),sha256.Sum256(bad),int64(len(bad)),true,l);e==nil{v.Close();t.Fatal("invalid break")}
}
