package main
import("os";"path/filepath";"testing")
func TestBacklogNativeExtTreeProof3414(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 base:="/workspace/scratch/59970b1bf780";oldPath:=filepath.Join(base,"zs-ext-xattr3403/xattrs.img");newPath:=filepath.Join(base,"zs-ext-update3408/updated.img")
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 old,e:=s.VolumeImportFile(oldPath,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);next,e:=s.VolumeImportFile(newPath,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
 projected,e:=s.ProjectExtFS(old.Volume,old.Gen,ExtFSProjectionOptions{});must(e)
 tree,e:=s.FileTreeOpenReader(projected.Tree,projected.Generation);must(e);defer tree.Close()
 a,e:=s.VolumeOpenExtFS(old.Volume,old.Gen,0,0);must(e);defer a.Close();b,e:=s.VolumeOpenExtFS(next.Volume,next.Gen,0,0);must(e);defer b.Close()
 check:=func(v *ExtFSView,path string,treePath string,want bool)(ExtFSFileMatch,*FileTreeFileReader){
  n,e:=v.Lookup(path);must(e);f,e:=tree.Open(treePath);must(e);p,e:=v.CompareTreeFile(n.Inode,f);must(e);if p.Equal!=want{t.Fatal("actual source/tree equality",path,p)};if want&&(p.NamedBytes+p.ZeroBytes+p.ComparedBytes!=n.Size||p.FirstDifference!=-1){t.Fatal("proof coverage",path,p)};return p,f
 }
 goProof,file:=check(a,"/beta/go","/beta/go",true);if goProof.NamedBytes==0||goProof.ComparedBytes>=file.Info.Size{t.Fatal("actual named proof absent",goProof)}
 same,_:=check(b,"/beta/go","/beta/go",true);if same.NamedBytes==0{t.Fatal("updated source lost all structural proof",same)}
 hole,_:=check(a,"/alpha/sparse.bin","/alpha/sparse.bin",true);if hole.ZeroBytes<7<<20-8192{t.Fatal("sparse zero proof",hole)}
 diff,_:=check(b,"/alpha/sparse.bin","/alpha/sparse.bin",false);if diff.FirstDifference!=135{t.Fatal("actual first edited sparse byte",diff)}
 raw,e:=os.Open(oldPath);must(e);defer raw.Close();st,e:=raw.Stat();must(e);v,e:=OpenExtFS(raw,st.Size(),0,0);must(e);n,e:=v.Lookup("/beta/go");must(e)
 fallback,e:=v.CompareTreeFile(n.Inode,file);must(e);if !fallback.Equal||fallback.NamedBytes!=0||fallback.ZeroBytes!=0||fallback.ComparedBytes!=file.Info.Size{t.Fatal("unretained reader full fallback",fallback)}
 // Actual one-byte Tree update, same path/size: prior retained Tree still
 // matches, new Tree generation fails exact proof at the altered byte.
 w,e:=s.FileTreeOpen(projected.Tree,projected.Generation);must(e);defer w.Close();h,e:=w.OpenFile("/beta/go",os.O_RDWR,0);must(e);var x [1]byte;_,e=h.ReadAt(x[:],0);must(e);x[0]^=1;_,e=h.WriteAt(x[:],0);must(e);must(h.Close());newTree,e:=w.Commit();must(e);must(w.Close())
 changed,e:=s.FileTreeOpenReader(newTree.Tree,newTree.Gen);must(e);defer changed.Close();cf,e:=changed.Open("/beta/go");must(e);n,e=a.Lookup("/beta/go");must(e);different,e:=a.CompareTreeFile(n.Inode,cf);must(e);if different.Equal||different.FirstDifference!=0{t.Fatal("same-sized changed Tree accepted",different)}
 t.Logf("actual unchanged Go tree proof old=%+v new=%+v sparse=%+v changed sparse first=%d raw fallback=%d",goProof,same,hole,diff.FirstDifference,fallback.ComparedBytes)
}
