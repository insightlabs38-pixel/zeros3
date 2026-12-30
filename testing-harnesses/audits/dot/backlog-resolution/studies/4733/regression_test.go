package main
import("bytes";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"syscall";"testing";"time")
func TestDuckDBPhysicalChunkEconomics4733(t *testing.T){
 var pairs struct{Rows []struct{Base,Target string;SameLogical bool}}
 var src struct{Rows []struct{Profile,File,SourceSHA string;SourceBytes,BlockSize int64}}
 readJSON:=func(path string,v any){b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,v);e!=nil{t.Fatal(e)}};readJSON("/tmp/zs-resume/studies/4731/out/reference.json",&pairs);readJSON("/tmp/zs-resume/studies/4717/out/source.json",&src)
 type item struct{profile string;raw []byte;bs int64};items:=map[string]item{};must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};for _,x:=range src.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4717_ROOT"),x.File));must(e);d:=sha256.Sum256(b);if hex.EncodeToString(d[:])!=x.SourceSHA||int64(len(b))!=x.SourceBytes{t.Fatal("source")};items[x.Profile]=item{x.Profile,b,x.BlockSize}}
 alloc:=func(dir string)int64{var n int64;must(filepath.Walk(dir,func(_ string,i os.FileInfo,e error)error{if e!=nil{return e};if st,ok:=i.Sys().(*syscall.Stat_t);ok{n+=st.Blocks*512};return nil}));return n}
 for _,p:=range pairs.Rows{base,target:=items[p.Base],items[p.Target];for _,mode:=range []string{"ordinary","physical"}{t.Run(p.Base+"--"+p.Target+"/"+mode,func(t *testing.T){
  dir:=t.TempDir();s,e:=OpenStore(dir);must(e);w,e:=s.fileTreeNew();must(e)
  put:=func(w *FileTree,x item){if mode=="ordinary"{must(w.Apply(&FileTreeOp{Op:"put",Path:"/db",Data:x.raw}));return};sink:=s.newArrivalSink(int64(len(x.raw)));defer sink.Abort();var chunks []FileTreePiece;for at:=int64(0);at<int64(len(x.raw));{n:=x.bs;if at<12288{n=4096};b:=x.raw[at:at+n];h:=sha256.Sum256(b);must(sink.Put(h,b));chunks=append(chunks,FileTreePiece{SHA256:hex.EncodeToString(h[:]),Length:n});at+=n};must(sink.Flush());must(w.Apply(&FileTreeOp{Op:"put",Path:"/db",Chunks:chunks}))}
  begin:=time.Now();put(w,base);a,e:=w.Commit();must(e);must(w.Close());s.sealSegments();before:=alloc(dir);baseTime:=time.Since(begin)
  w,e=s.FileTreeOpen(a.Tree,a.Gen);must(e);begin=time.Now();put(w,target);b,e:=w.Commit();must(e);must(w.Close());s.sealSegments();after:=alloc(dir);newTime:=time.Since(begin);must(s.Close());s,e=OpenStore(dir);must(e);defer s.Close()
  verify:=func(root *FileTreeRoot,want []byte){r,e:=s.FileTreeOpenReader(root.Tree,root.Gen);must(e);defer r.Close();if r.root.Commitment()!=root.Commitment(){t.Fatal("root")};f,e:=r.Open("/db");must(e);got:=make([]byte,len(want));n,e:=f.ReadAt(got,0);must(e);if n!=len(got)||!bytes.Equal(got,want){t.Fatal("exact source recovery")}}
  start:=time.Now();verify(a,base.raw);verify(b,target.raw);v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal("deep store",v.Issues)};t.Logf("base=%s target=%s mode=%s logicalSame=%t baseAllocated=%d bothAllocated=%d incrementalAllocated=%d originalBase=%d originalTarget=%d observedBase=%s observedUpdate=%s observedReopenDeep=%s",p.Base,p.Target,mode,p.SameLogical,before,after,after-before,len(base.raw),len(target.raw),baseTime,newTime,time.Since(start))
 })}}
}
