package main
import("archive/tar";"bytes";"context";"crypto/sha256";"fmt";"io";"path/filepath";"strings";"testing")
func TestBacklogNativeExtProjectionCompose3429(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 base:="/workspace/scratch/59970b1bf780";store:=t.TempDir();s,e:=OpenStore(store);must(e)
 source,e:=s.VolumeImportFile(filepath.Join(base,"zs-ext-xattr3403/xattrs.img"),VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
 tree,e:=s.ProjectExtFS(source.Volume,source.Gen,ExtFSProjectionOptions{Verify:true});must(e)
 must(s.CreateBucket("projected-files"))
 const goSHA="1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8";const sparseSHA="c4a9c70cf823108641c6d458729ee60c7c4aca8837a10d979e821b41b6353d11"
 for _,x:=range []struct{path,key,sha string;size int64}{{"/beta/go","go",goSHA,17142188},{"/alpha/sparse.bin","sparse",sparseSHA,7340032}}{
  res,e:=s.Compose(context.Background(),ComposeRequest{Version:2,Bucket:"projected-files",Key:x.key,Sources:[]ComposeSource{{Tree:tree.Tree,Generation:tree.Generation,Path:x.path}},SHA256:x.sha,Size:&x.size});must(e);if res.SHA256!=x.sha||res.Size!=x.size||len(res.Sources)!=1||res.Sources[0].Generation!=tree.Generation{t.Fatal("projected file object",res)}
  t.Logf("actual %s composed object=%d reusable whole-source bytes=%d exact SHA",x.path,res.Size,res.Reused)
 }
 tarResult,e:=s.Compose(context.Background(),ComposeRequest{Version:2,Bucket:"projected-files",Key:"archive",Sources:[]ComposeSource{{Tree:tree.Tree,Generation:tree.Generation,Path:"/",Tar:true}}});must(e);if tarResult.Size<=0{t.Fatal("empty tree archive")}
 _,archiveBefore,e:=s.GetObject("projected-files","archive");must(e);tarSHA:=fmt.Sprintf("%x",sha256.Sum256(archiveBefore))
 // The object owner's manifests must hold referenced content independently.
 must(s.VolumeDelete(source.Volume));must(s.FileTreeDelete(tree.Tree));must(s.Close());s,e=OpenStore(store);must(e);defer s.Close()
 for _,x:=range []struct{key,sha string}{{"go",goSHA},{"sparse",sparseSHA},{"archive",tarSHA}}{_,b,e:=s.GetObject("projected-files",x.key);must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=x.sha{t.Fatal("object after projected roots retired",x.key)}}
 _,archive,e:=s.GetObject("projected-files","archive");must(e);rd:=tar.NewReader(bytes.NewReader(archive))
 bodies:=map[string]string{};links:=map[string]string{};var symlink string
 for {h,e:=rd.Next();if e==io.EOF{break};must(e);name:=strings.TrimPrefix(h.Name,"./");name=strings.TrimPrefix(name,"/")
  switch h.Typeflag{case tar.TypeReg,tar.TypeRegA:hash:=sha256.New();_,e=io.Copy(hash,rd);must(e);bodies[name]=fmt.Sprintf("%x",hash.Sum(nil));case tar.TypeLink:links[name]=strings.TrimPrefix(strings.TrimPrefix(h.Linkname,"./"),"/");case tar.TypeSymlink:if name=="alpha/symlink"{symlink=h.Linkname}}
 }
 if bodies["alpha/sparse.bin"]!=sparseSHA||symlink!="../beta/go"{t.Fatal("actual archive sparse or link semantics",bodies,symlink)}
 if !(bodies["alpha/hardlink"]==goSHA&&links["beta/go"]=="alpha/hardlink"||bodies["beta/go"]==goSHA&&links["alpha/hardlink"]=="beta/go"){t.Fatal("actual hardlink archive semantics",links)}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
 t.Logf("actual projected FileTree -> S3 object and portable archive exact after source volume and tree removed, archive=%d bytes",tarResult.Size)
}
