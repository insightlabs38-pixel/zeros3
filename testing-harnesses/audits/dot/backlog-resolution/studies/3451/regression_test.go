package main
import("crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"strings";"testing")
func TestBacklogNativeEROFS3451(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,Kind,SHA,Target string;Mode uint16;Size int64;Xattrs map[string]string}
 var expected struct{Namespace []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3448/out/result.json");must(e);must(json.Unmarshal(b,&expected));if len(expected.Namespace)!=1212{t.Fatal("actual source scope")}
 // Explicit wire names for the two integer layout fields.
 type selected struct{Path string;NID uint64;Layout int;InodeSize int `json:"inode_size"`;Links uint32;Mode uint16;Size int64;AttrBytes int64 `json:"attr_bytes"`}
 var native struct{Receipts []struct{File string;Block int64;Root uint64;Records int;Selected []selected}};b,e=os.ReadFile("/tmp/zs-resume/studies/3450/out/result.json");must(e);must(json.Unmarshal(b,&native))
 want:=map[string]row{};for _,x:=range expected.Namespace{want[x.Path]=x}
 verify:=func(v *EROFSView,m int){
  receipt:=native.Receipts[m];if v.block!=receipt.Block||v.RootNID()!=receipt.Root||receipt.Records!=len(want){t.Fatal("geometry",receipt.File)}
  seen:=map[string]bool{};known:=map[string]EROFSNode{};var walk func(uint64,string)
  walk=func(nid uint64,path string){n,e:=v.Node(nid);must(e);kind:=n.Mode&0xf000
   if path!=""{x,ok:=want[path];if !ok||seen[path]||n.Mode&0xfff!=x.Mode||n.UID!=0||n.GID!=0||n.Seconds!=1610000000||n.Nanos!=0||!n.MtimeKnown{t.Fatal("namespace metadata",path,n,x)};seen[path]=true;known[path]=n
    a,e:=v.Xattrs(nid);must(e);if len(a)!=len(x.Xattrs){t.Fatal("xattr count",path,a,x.Xattrs)};for _,z:=range a{if fmt.Sprintf("%x",sha256.Sum256(z.Value))!=x.Xattrs[z.Name]{t.Fatal("xattr",path,z.Name)}}
    if kind==0x8000||kind==0xa000{if kind==0x8000&&(x.Kind!="file"||n.Size!=x.Size)||kind==0xa000&&x.Kind!="link"{t.Fatal("file type or size",path,n,x)};r:=&EROFSFile{v:v,node:n};h:=sha256.New();k,e:=io.Copy(h,io.NewSectionReader(r,0,n.Size));must(e);wantSHA:=x.SHA;if kind==0xa000{wantSHA=fmt.Sprintf("%x",sha256.Sum256([]byte(x.Target)))};if k!=n.Size||fmt.Sprintf("%x",h.Sum(nil))!=wantSHA{t.Fatal("file bytes",path)}
    }else if kind!=0x4000||x.Kind!="dir"{t.Fatal("directory",path,n,x)}
   }
   if kind==0x4000{must(v.ListDir(nid,func(d EROFSDirEntry)error{q,e:=v.Node(d.NID);if e!=nil{return e};if d.Type!=0&&d.Type!=erofsType(q.Mode){t.Fatal("dirent type",d)};walk(d.NID,strings.TrimPrefix(path+"/"+d.Name,"/"));return nil}))}
  };walk(v.RootNID(),"");if len(seen)!=len(want){t.Fatal("missing namespace",len(seen))}
  if known["large.bin"].NID!=known["nested/hard.bin"].NID||known["large.bin"].Links!=2{t.Fatal("hardlink identity")}
  for _,x:=range receipt.Selected{n,e:=v.Lookup("/"+x.Path);must(e);if n.NID!=x.NID||n.Layout!=x.Layout||n.InodeSize!=x.InodeSize||n.Links!=x.Links||n.Mode!=x.Mode||n.Size!=x.Size||n.XattrBytes!=x.AttrBytes{t.Fatal("independent physical metadata",x.Path,n,x)}}
  f,e:=v.OpenFile("/large.bin");must(e);p:=make([]byte,8211);n,e:=f.ReadAt(p,4093);must(e);if n!=len(p){t.Fatal("selected physical range")}
  actual,e:=os.Open("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go");must(e);defer actual.Close();q:=make([]byte,len(p));_,e=actual.ReadAt(q,4093);must(e);if fmt.Sprintf("%x",sha256.Sum256(p))!=fmt.Sprintf("%x",sha256.Sum256(q)){t.Fatal("selected exact file bytes")}
  t.Logf("actual %s %d exact paths, raw namespace/inline/shared metadata, source ranges",receipt.File,len(seen))
 }
 root:="/workspace/scratch/59970b1bf780/zs-erofs3448";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 for i,m:=range native.Receipts{p:=filepath.Join(root,m.File);f,e:=os.Open(p);must(e);st,e:=f.Stat();must(e);v,e:=OpenEROFS(f,st.Size(),0,0);must(e);verify(v,i);must(f.Close())
  if i==2{r,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);v,e:=s.VolumeOpenEROFS(r.Volume,r.Gen,0,0);must(e);defer v.Close();verify(v,i);w,e:=s.VolumeOpenWriter(r.Volume,r.Gen);must(e);defer w.Close();_,e=w.WriteAt([]byte{0},1024);must(e);_,e=w.Commit();must(e);if bad,e:=s.VolumeOpenEROFS(r.Volume,0,0,0);e==nil{bad.Close();t.Fatal("invalid new image")};verify(v,i)}
 }
 z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
}
