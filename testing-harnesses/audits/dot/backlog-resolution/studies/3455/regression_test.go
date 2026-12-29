package main
import("crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"strings";"testing")
func TestBacklogNativeEROFSSplit3455(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,Kind,SHA,Target string;Mode uint16;Size int64;Xattrs map[string]string}
 var expected struct{Namespace []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3448/out/result.json");must(e);must(json.Unmarshal(b,&expected));want:=map[string]row{};for _,r:=range expected.Namespace{delete(r.Xattrs,"user.unique");want[r.Path]=r}
 type selected struct{Path string;NID uint64;Layout int;InodeSize int `json:"inode_size"`;Links uint32;Mode uint16;Size int64;AttrBytes int64 `json:"attr_bytes"`}
 var ref struct{Block int64;Root uint64;Records int;DeviceBlocks,UnifiedStart uint32;ExternalBytes int64 `json:"external_bytes"`;Selected []selected}
 b,e=os.ReadFile("/tmp/zs-resume/studies/3454/out/result.json");must(e);must(json.Unmarshal(b,&ref));if ref.Records!=1212||ref.ExternalBytes!=4238427{t.Fatal("actual reference")}
 verify:=func(v *EROFSView){if v.block!=512||v.root!=ref.Root||len(v.devices)!=1||v.devices[0].blocks!=8600||v.devices[0].unified!=218{t.Fatal("device geometry")}
  seen:=map[string]bool{};var mapped int64;var walk func(uint64,string)
  walk=func(nid uint64,path string){n,e:=v.Node(nid);must(e);kind:=n.Mode&0xf000
   if path!=""{r,ok:=want[path];if !ok||seen[path]||n.Mode&0xfff!=r.Mode{t.Fatal("namespace",path,n,r)};seen[path]=true;a,e:=v.Xattrs(nid);must(e);if len(a)!=len(r.Xattrs){t.Fatal("xattrs",path,a,r.Xattrs)};for _,x:=range a{if fmt.Sprintf("%x",sha256.Sum256(x.Value))!=r.Xattrs[x.Name]{t.Fatal("xattr",path,x.Name)}}
    if kind==0x8000||kind==0xa000{f:=&EROFSFile{v:v,node:n};h:=sha256.New();k,e:=io.Copy(h,io.NewSectionReader(f,0,n.Size));must(e);w:=r.SHA;if kind==0xa000{w=fmt.Sprintf("%x",sha256.Sum256([]byte(r.Target)))};if k!=n.Size||fmt.Sprintf("%x",h.Sum(nil))!=w{t.Fatal("external file bytes",path)}
     must(v.mapDeviceRange(n,0,n.Size,func(dev uint16,logical,physical,k int64,zero bool)error{if !zero&&dev==1{mapped+=k};return nil}))
    }
   }
   if kind==0x4000{must(v.ListDir(nid,func(x EROFSDirEntry)error{walk(x.NID,strings.TrimPrefix(path+"/"+x.Name,"/"));return nil}))}
  };walk(v.root,"");if len(seen)!=len(want)||mapped!=ref.ExternalBytes{t.Fatal("exact external mapped scope",len(seen),mapped)}
  for _,x:=range ref.Selected{n,e:=v.Lookup("/"+x.Path);must(e);if n.NID!=x.NID||n.Layout!=x.Layout||n.InodeSize!=x.InodeSize||n.Links!=x.Links||n.Mode!=x.Mode||n.Size!=x.Size||n.XattrBytes!=x.AttrBytes{t.Fatal("selected independent metadata",x.Path,n,x)}}
  f,e:=v.OpenFile("/large.bin");must(e);p:=make([]byte,12345);n,e:=f.ReadAt(p,4093);must(e);if n!=len(p){t.Fatal("selected external range")};src,e:=os.Open("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go");must(e);defer src.Close();q:=make([]byte,len(p));_,e=src.ReadAt(q,4093);must(e);if sha256.Sum256(p)!=sha256.Sum256(q){t.Fatal("exact external selected bytes")}
  t.Logf("actual split EROFS 512-byte index, exact %d paths and %d logical external bytes",len(seen),mapped)
 }
 d:="/workspace/scratch/59970b1bf780/zs-erofs3448/split3453";primary:=filepath.Join(d,"index-1.img");extra:=filepath.Join(d,"source.tar")
 f,e:=os.Open(primary);must(e);defer f.Close();g,e:=os.Open(extra);must(e);defer g.Close();a,e:=f.Stat();must(e);bstat,e:=g.Stat();must(e)
 if _,e=OpenEROFS(f,a.Size(),0,0);e==nil{t.Fatal("missing external source accepted")}
 if _,e=OpenEROFSDevices(f,a.Size(),0,0,[]EROFSDeviceSource{{Reader:g,Size:bstat.Size(),Length:bstat.Size()-512}});e==nil{t.Fatal("short external source accepted")}
 v,e:=OpenEROFSDevices(f,a.Size(),0,0,[]EROFSDeviceSource{{Reader:g,Size:bstat.Size()}});must(e);verify(v)
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();p,e:=s.VolumeImportFile(primary,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);q,e:=s.VolumeImportFile(extra,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
 held,e:=s.VolumeOpenEROFSDevices(p.Volume,p.Gen,0,0,[]EROFSVolumeDevice{{Volume:q.Volume,Generation:q.Gen}});must(e);defer held.Close();verify(held)
 w,e:=s.VolumeOpenWriter(q.Volume,q.Gen);must(e);defer w.Close();_,e=w.WriteAt([]byte{0},1024);must(e);_,e=w.Commit();must(e);verify(held)
 z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
}
