package main
import("archive/tar";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"testing")
type backlogTarCount3474 struct{r io.ReaderAt;bytes int64}
func(c *backlogTarCount3474)ReadAt(p []byte,o int64)(int,error){n,e:=c.r.ReadAt(p,o);c.bytes+=int64(n);return n,e}
func TestBacklogNativeTARSparse3474(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 root:="/workspace/scratch/59970b1bf780/zs-erofs3448";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 type receipt struct{TarSize int64 `json:"tar_size"`;LogicalSize int64 `json:"logical_size"`;LogicalSHA string `json:"logical_sha"`}
 for i,id:=range []string{"3471","3472"}{var ref receipt;b,e:=os.ReadFile("/tmp/zs-resume/studies/"+id+"/out/result.json");must(e);must(json.Unmarshal(b,&ref));folder:="sparse3467";if i==1{folder="sparse3472"};d:=filepath.Join(root,folder);p:=filepath.Join(d,"normalized-a.tar")
  verify:=func(v *TarView){f,e:=v.OpenFile("sparse.bin");must(e);n:=f.Info();if n.Header.Size!=ref.LogicalSize||len(n.Extents())!=3{t.Fatal("actual sparse logical view",n.Header.Size,n.Extents())}
   var data int64;for _,r:=range n.Extents(){data+=r.Length};if data!=24576{t.Fatal("physical mapped",data)}
   h:=sha256.New();z,e:=io.Copy(h,io.NewSectionReader(f,0,n.Header.Size));must(e);if z!=ref.LogicalSize||fmt.Sprintf("%x",h.Sum(nil))!=ref.LogicalSHA{t.Fatal("exact native logical sparse hash")}
   src,e:=os.Open(filepath.Join(d,"source/sparse.bin"));must(e);defer src.Close();for _,off:=range []int64{8192-7,16<<20-13,32<<20,n.Header.Size-8211,n.Header.Size-29}{k:=min(int64(8191),n.Header.Size-off);a,b:=make([]byte,k),make([]byte,k);x,e:=f.ReadAt(a,off);must(e);y,e:=src.ReadAt(b,off);must(e);if x!=y||sha256.Sum256(a)!=sha256.Sum256(b){t.Fatal("selected sparse read",off)}}
   a:=n.Extents();a[0].Physical=-1;n.Header.PAXRecords["GNU.sparse.name"]="changed";q,e:=v.Lookup("sparse.bin");must(e);if q.Extents()[0].Physical<0||q.Header.PAXRecords["GNU.sparse.name"]=="changed"{t.Fatal("caller mutated immutable metadata")}
  }
  f,e:=os.Open(p);must(e);c:=&backlogTarCount3474{r:f};v,e:=OpenTARView(c,ref.TarSize,0,0);must(e);indexBytes:=c.bytes;verify(v);must(f.Close())
  vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);held,e:=s.VolumeOpenTAR(vr.Volume,vr.Gen,0,0);must(e);defer held.Close();verify(held);w,e:=s.VolumeOpenWriter(vr.Volume,vr.Gen);must(e);defer w.Close();_,e=w.WriteAt([]byte{1},0);must(e);_,e=w.Commit();must(e);if bad,e:=s.VolumeOpenTAR(vr.Volume,0,0,0);e==nil{bad.Close();t.Fatal("changed raw header accepted")};verify(held)
  t.Logf("actual GNU sparse %s logical=%d physical=%d indexed source bytes=%d exact",id,ref.LogicalSize,ref.TarSize,indexBytes)
 }
 type row struct{Path,Kind,SHA,Target string;Size int64}
 var data struct{Namespace []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3448/out/result.json");must(e);must(json.Unmarshal(b,&data));p:=filepath.Join(root,"split3453/source.tar");f,e:=os.Open(p);must(e);defer f.Close();st,e:=f.Stat();must(e);c:=&backlogTarCount3474{r:f};v,e:=OpenTARView(c,st.Size(),0,0);must(e);indexBytes:=c.bytes;var entries int;must(v.List(func(n TarNode)error{entries++;return nil}));if entries!=len(data.Namespace){t.Fatal("actual ordinary scope",entries)}
 for _,x:=range data.Namespace{n,e:=v.Lookup(x.Path);must(e);if x.Kind=="dir"{if n.Header.Typeflag!=tar.TypeDir{t.Fatal("dir",x.Path)};continue};if x.Kind=="link"{if n.Header.Typeflag!=tar.TypeSymlink||n.Header.Linkname!=x.Target{t.Fatal("symlink",x.Path)};continue};f,e:=v.OpenFile(x.Path);must(e);h:=sha256.New();z,e:=io.Copy(h,io.NewSectionReader(f,0,x.Size));must(e);if z!=x.Size||fmt.Sprintf("%x",h.Sum(nil))!=x.SHA{t.Fatal("ordinary or hardlink exact",x.Path)}}
 t.Logf("actual ordinary TAR %d exact paths, physical=%d indexed source bytes=%d, hardlinks and symlinks",entries,st.Size(),indexBytes)
 r,e:=s.Verify(true);must(e);if !r.OK(){t.Fatal(r.Issues)}
}
