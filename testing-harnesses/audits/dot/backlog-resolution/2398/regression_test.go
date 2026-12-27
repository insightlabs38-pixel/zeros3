package main
import("bytes";"crypto/sha256";"fmt";"io";"os";"path/filepath";"testing")
func TestBacklogRecallReuse2398(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base235/zeros3.go");must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!="f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69"{t.Fatal("owner source")}
 dir:=t.TempDir();s,e:=OpenStore(filepath.Join(dir,"store"));must(e)
 r,e:=s.FileTreeCreate();must(e);w,e:=s.FileTreeOpen(r.Tree,r.Gen);must(e)
 create:=func(w *FileTree,k string,p []byte){f,e:=w.OpenFile(k,os.O_CREATE|os.O_TRUNC|os.O_WRONLY,0644);must(e);n,e:=f.WriteAt(p,0);must(e);if n!=len(p){t.Fatal("native write")};must(f.Close())}
 body:=raw[:4<<20];additional:=raw[5<<20:10<<20];create(w,"/shared",body);r,e=w.Commit();must(e);must(w.Close())
 w,e=s.FileTreeOpen(r.Tree,r.Gen);must(e);create(w,"/new",additional);r2,e:=w.Commit();must(e);must(w.Close())
 roots:=[]archiveRoot{{Kind:"tree",ID:r.Tree,Generation:r.Gen},{Kind:"tree",ID:r2.Tree,Generation:r2.Gen}}
 archive:=filepath.Join(dir,"archive.tar");af,e:=os.Create(archive);must(e);_,e=writeArchive(s,nil,roots,af,archiveOptions{codec:archRaw,workers:2});must(e);must(af.Close());must(s.Close())
 var dirs []string;for i:=range 6{p:=filepath.Join(dir,fmt.Sprintf("media%d",i));must(os.Mkdir(p,0755));dirs=append(dirs,p)}
 st,e:=writeMedia(archive,4,2,dirs,"owned repeat recall");must(e);if len(st.Media)!=6{t.Fatal("actual media")}
 prior:=filepath.Join(dir,"prior");a,e:=runRecall(prior,[]archiveRoot{roots[0]},nil,nil,st.Media,mediaGeometries["disk"],false);must(e);if a.Status!="complete"||a.Staged==0{t.Fatal("actual prior",a)}
 digests:=func(d string)map[string][32]byte{out:=map[string][32]byte{};es,e:=os.ReadDir(d);must(e);for _,x:=range es{if x.IsDir(){continue};b,e:=os.ReadFile(filepath.Join(d,x.Name()));must(e);out[x.Name()]=sha256.Sum256(b)};return out}
 before:=digests(prior)
 both:=filepath.Join(dir,"next")
 b,e:=runRecall(both,[]archiveRoot{roots[1]},nil,nil,[]string{prior},mediaGeometries["disk"],false);must(e)
 if b.ReusedBytes<=0||b.ReusedBytes>b.Staged{t.Fatal("actual reused slices",b)}
 t.Logf("prior_staged=%d next_needed=%d prior_only_reused=%d prior_only_staged=%d status=%s model=%f",a.Staged,b.Needed,b.ReusedBytes,b.Staged,b.Status,b.ModelSec)
 // Add physical media after recall and mix in either order. Native body verification remains authoritative.
 mixed:=append([]string{st.Media[0],prior},st.Media[1:]...)
 c,e:=runRecall(both,nil,nil,nil,mixed,mediaGeometries["disk"],false);must(e);if c.Status!="complete"{t.Fatal("actual completed reuse",c)}
 for _,names:=range [][]string{{both},{prior,st.Media[0],st.Media[1],st.Media[2],st.Media[3]},{st.Media[0],prior,st.Media[1],st.Media[2],st.Media[3]}}{
  bs,e:=openBundles(names,false);must(e);root,e:=bs.FileTreeRootAt(r2.Tree,r2.Gen);must(e);if root.commit!=r2.commit{t.Fatal("native exact root")}
  rd,e:=bs.FileTreeOpenReader(root.Tree,root.Gen);must(e);for _,row:=range []struct{k string;p []byte}{{"/shared",body},{"/new",additional}}{f,e:=rd.Open(row.k);must(e);p:=make([]byte,len(row.p));n,e:=f.ReadAt(p,0);if e!=nil&&e!=io.EOF{must(e)};if n!=len(p)||!bytes.Equal(p,row.p){t.Fatal("actual selected body")}};must(rd.Check());must(rd.Close());closeBundles(bs)
 }
 if _,e=runRecall(both,nil,nil,nil,[]string{both},mediaGeometries["disk"],false);e==nil{t.Fatal("target self source accepted")}
 if m,_,e:=openMedia([]string{prior,prior});e==nil{for _,x:=range m{x.Close()};t.Fatal("duplicate source")}
 // Independently copied recall metadata that disagrees with actual original medium must never become a source.
 bad:=filepath.Join(dir,"bad");must(os.CopyFS(bad,os.DirFS(prior)));f,e:=os.OpenFile(filepath.Join(bad,"slices.bin"),os.O_RDWR,0644);must(e);one:=make([]byte,1);_,e=f.ReadAt(one,0);must(e);one[0]^=1;_,e=f.WriteAt(one,0);must(e);must(f.Close())
 for _,names:=range [][]string{{bad,st.Media[0]},{st.Media[0],bad},{bad,prior}}{if m,_,e:=openMedia(names);e==nil{for _,x:=range m{x.Close()};t.Fatal("inconsistent recorded digest accepted")}}
 after:=digests(prior);if len(after)!=len(before){t.Fatal("prior source files modified")};for k,h:=range before{if after[k]!=h{t.Fatal("prior source modified",k)}}
 t.Logf("final_staged=%d additional_reused=%d status=%s prior_unchanged=true",c.Staged,c.ReusedBytes,c.Status)
}
