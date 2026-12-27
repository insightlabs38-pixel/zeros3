package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"slices";"testing")
func TestBacklogRecallCheck2397(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base235/zeros3.go");must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!="f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69"{t.Fatal("owner source")}
 dir:=t.TempDir();s,e:=OpenStore(filepath.Join(dir,"store"));must(e)
 r,e:=s.FileTreeCreate();must(e);w,e:=s.FileTreeOpen(r.Tree,r.Gen);must(e)
 body:=bytes.Clone(raw[:2<<20]);f,e:=w.OpenFile("/body",os.O_CREATE|os.O_TRUNC|os.O_WRONLY,0644);must(e);n,e:=f.WriteAt(body,0);must(e);if n!=len(body){t.Fatal("source write")};must(f.Close());r,e=w.Commit();must(e);must(w.Close())
 // A second native generation shares most data. Both actual roots are inside one native archive.
 w,e=s.FileTreeOpen(r.Tree,r.Gen);must(e);nextBody:=bytes.Clone(body);copy(nextBody[8192:16384],raw[3<<20:3<<20+8192]);f,e=w.OpenFile("/body",os.O_WRONLY,0644);must(e);n,e=f.WriteAt(nextBody[8192:16384],8192);must(e);if n!=8192{t.Fatal("source edit")};must(f.Close());r2,e:=w.Commit();must(e);must(w.Close())
 roots:=[]archiveRoot{{Kind:"tree",ID:r.Tree,Generation:r.Gen},{Kind:"tree",ID:r2.Tree,Generation:r2.Gen}}
 archive:=filepath.Join(dir,"archive.tar");af,e:=os.Create(archive);must(e);_,e=writeArchive(s,nil,roots,af,archiveOptions{codec:archRaw,workers:2});must(e);must(af.Close());must(s.Close())
 var dirs []string;for i:=range 6{p:=filepath.Join(dir,fmt.Sprintf("media%d",i));must(os.Mkdir(p,0755));dirs=append(dirs,p)}
 st,e:=writeMedia(archive,4,2,dirs,"owned local recall check");must(e);if len(st.Media)!=6{t.Fatal("actual media")}
 jobdir:=filepath.Join(dir,"job");staged,e:=runRecall(jobdir,[]archiveRoot{roots[1]},nil,nil,st.Media,mediaGeometries["disk"],false);must(e);if staged.Status!="complete"||staged.Staged==0{t.Fatal("native complete recall",staged)}
 checkRoot:=func(){bs,e:=openBundles([]string{jobdir},false);must(e);defer closeBundles(bs);r,e:=bs.FileTreeRootAt(r2.Tree,r2.Gen);must(e);if r.commit!=r2.commit{t.Fatal("native root identity")};rd,e:=bs.FileTreeOpenReader(r.Tree,r.Gen);must(e);defer rd.Close();fr,e:=rd.Open("/body");must(e);b:=make([]byte,len(nextBody));n,e:=fr.ReadAt(b,0);if e!=nil&&e!=io.EOF{must(e)};if n!=len(b)||!bytes.Equal(b,nextBody){t.Fatal("native source bytes")};must(rd.Check())}
 checkRoot()
 m,e:=openRecallSet(jobdir);must(e);g:=m.g;m.Close()
 var job RecallJob;jobBytes,e:=os.ReadFile(filepath.Join(jobdir,recallFile));must(e);must(json.Unmarshal(jobBytes,&job))
 j,slice:=-1,-1;for col,xs:=range job.Need{if len(xs)>0{j,slice=col,xs[0];break}};if j<0{t.Fatal("no actual staged need")}
 oldDone,e:=readRecallDone(jobdir,j,g.slices(j));must(e);if !oldDone[slice]{t.Fatal("actual staged marker")}
 // Healthy explicit checker must preserve markers and report exact coverage.
 oldMarker,e:=os.ReadFile(recallPath(jobdir,"done",j));must(e);healthy,e:=checkRecall(jobdir,st.Media[:1]);must(e);if healthy.Unmarked!=0||healthy.Checked==0||!healthy.ComparedMedia{t.Fatal("healthy check",healthy)};b,e:=os.ReadFile(recallPath(jobdir,"done",j));must(e);if !bytes.Equal(b,oldMarker){t.Fatal("healthy markers rewritten")}
 // Same-version operations cannot rewrite done while a run holds its job lock.
 lock,e:=lockRecall(jobdir);must(e);if _,e=checkRecall(jobdir,nil);e==nil{t.Fatal("check lock not enforced")};if _,e=runRecall(jobdir,nil,nil,nil,st.Media,mediaGeometries["disk"],false);e==nil{t.Fatal("run lock not enforced")};must(lock.Close())
 // Owned scratch slice damaged after completion: ordinary job remains unchanged until explicit check.
 cf,e:=os.OpenFile(recallPath(jobdir,"col",j),os.O_RDWR,0600);must(e);lo,hi:=g.span(j,slice);if hi<=lo{t.Fatal("actual span")};one:=make([]byte,1);_,e=cf.ReadAt(one,lo);must(e);one[0]^=1;_,e=cf.WriteAt(one,lo);must(e);must(cf.Sync());must(cf.Close())
 first,e:=checkRecall(jobdir,nil);must(e);if first.Unmarked!=1||first.ComparedMedia||first.Checked!=healthy.Checked{t.Fatal("local recorded digest result",first)}
 newDone,e:=readRecallDone(jobdir,j,g.slices(j));must(e);oldDone[slice]=false;if !slices.Equal(oldDone,newDone){t.Fatal("unrelated markers changed")}
 b,e=os.ReadFile(filepath.Join(jobdir,recallFile));must(e);if !bytes.Equal(b,jobBytes){t.Fatal("plan modified")}
 // No supplied source means waiting; actual medium then re-stages precisely missing data.
 waiting,e:=runRecall(jobdir,nil,nil,nil,nil,mediaGeometries["disk"],false);must(e);if waiting.Status!="waiting"{t.Fatal("damaged marker still counted",waiting)}
 restored,e:=runRecall(jobdir,nil,nil,nil,st.Media,mediaGeometries["disk"],false);must(e);if restored.Status!="complete"{t.Fatal("native repair progress",restored)};checkRoot()
 // Missing owned temporary column invalidates its recorded slices only.
 done,e:=readRecallDone(jobdir,j,g.slices(j));must(e);count:=0;for _,z:=range done{if z{count++}};if count<1{t.Fatal("fixture")}
 must(os.Remove(recallPath(jobdir,"col",j)));lost,e:=checkRecall(jobdir,st.Media[:1]);must(e);if lost.Unmarked!=count{t.Fatal("missing staged column",lost,count)}
 restored,e=runRecall(jobdir,nil,nil,nil,st.Media,mediaGeometries["disk"],false);must(e);if restored.Status!="complete"{t.Fatal("restage missing",restored)};checkRoot()
 // Public CLI valid invocation routes to exact same check and does no further changes.
 runArchive([]string{"recall","-job",jobdir,"-check",st.Media[0]})
 final,e:=checkRecall(jobdir,st.Media[:1]);must(e);if final.Unmarked!=0||final.Checked!=healthy.Checked{t.Fatal("final exact checked",final)}
 t.Logf("native recall healthy=%d damaged_unmarked=%d missing_unmarked=%d restored=%s final=%d",healthy.Checked,first.Unmarked,lost.Unmarked,restored.Status,final.Checked)
}
