package main
import("crypto/sha256";"fmt";"io";"os";"path/filepath";"runtime";"testing";"time")
func TestBacklogNativeDenseZeroIngest3517(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 base:="/workspace/scratch/59970b1bf780/zs-composefs3503/objects";sources:=[]string{"b6/58077dffa6cd833dc9dab1f96e5c62b8ff236be7668270bcb72487eca23b7c","a0/04161b4755808095604b44407b326c8fa926a15e699113fa790f06e8568dfe","60/1065b058a46b860853468a88759f8660821b5d553365f72a8128d0789d0e31"}
 type result struct{Wall time.Duration;Alloc,Physical,Read,Write,Punch int64}
 run:=func(src string,skip,update bool)result{
  s,e:=OpenStore(t.TempDir());must(e);defer s.Close();tree,e:=s.fileTreeNew();must(e);defer tree.Close();in,e:=os.Open(src);must(e);defer in.Close();st,e:=in.Stat();must(e);size:=st.Size();f,e:=tree.OpenFile("/data",os.O_CREATE|os.O_RDWR,0o644);must(e);must(f.Truncate(size));if update{for _,off:=range []int64{0,size/2/4096*4096,max(int64(0),size-4096)}{p:=make([]byte,min(int64(4096),size-off));for i:=range p{p[i]=byte(i+1)};_,e=f.WriteAt(p,off);must(e)}};must(f.Close())
  root,e:=tree.Commit();must(e);must(tree.Close());tree,e=s.FileTreeOpen(root.Tree,root.Gen);must(e);defer tree.Close();f,e=tree.OpenFile("/data",os.O_RDWR,0);must(e)
  buf:=make([]byte,1<<20);var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a);beg:=time.Now();var r result
  for at:=int64(0);at<size;{n:=min(int64(len(buf)),size-at);nn,e:=in.ReadAt(buf[:n],at);must(e);if int64(nn)!=n{t.Fatal("source short")};r.Read+=n
   if !skip{_,e=f.WriteAt(buf[:n],at);must(e);r.Write+=n}else{
    for off:=int64(0);off<n;{k:=min(int64(4096),n-off);zero:=k==4096&&volIsZero(buf[off:off+k]);end:=off+k
     for end<n{j:=min(int64(4096),n-end);if (j==4096&&volIsZero(buf[end:end+j]))!=zero{break};end+=j}
     if zero{if update{must(f.Punch(at+off,end-off))};r.Punch+=end-off}else{_,e=f.WriteAt(buf[off:end],at+off);must(e);r.Write+=end-off};off=end
    }
   };at+=n
  };must(f.Truncate(size));must(f.Close());dst,e:=tree.Commit();must(e);r.Wall=time.Since(beg);runtime.ReadMemStats(&b);r.Alloc=int64(b.TotalAlloc-a.TotalAlloc)
  q,e:=s.FileTreeOpenReader(dst.Tree,dst.Gen);must(e);defer q.Close();rd,e:=q.Open("/data");must(e);h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(rd,0,size));must(e);hh:=sha256.New();k,e:=io.Copy(hh,io.NewSectionReader(in,0,size));must(e);if n!=k||fmt.Sprintf("%x",h.Sum(nil))!=fmt.Sprintf("%x",hh.Sum(nil)){t.Fatal("exact dense/sparse file bytes")}
  must(rd.Extents(func(e FileTreeExtent)error{r.Physical+=e.Len;return nil}));z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)};return r
 }
 for j,src:=range sources{p:=filepath.Join(base,src);for _,update:=range []bool{false,true}{for rep:=0;rep<3;rep++{var stock,other result;if rep%2==0{stock=run(p,false,update);other=run(p,true,update)}else{other=run(p,true,update);stock=run(p,false,update)};if stock.Read!=other.Read||other.Write+other.Punch!=stock.Read{t.Fatal("source accounting")};t.Logf("actual object=%d update=%t rep=%d stock=%+v zero-span=%+v",j,update,rep,stock,other)}}}
}
