package main
import("crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"testing")
func TestBacklogNativeEROFSSparseDevice3473(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type receipt struct{IndexSize int64 `json:"index_size"`;TarSize int64 `json:"tar_size"`;LogicalSHA string `json:"logical_sha"`;LogicalSize int64 `json:"logical_size"`}
 root:="/workspace/scratch/59970b1bf780/zs-erofs3448";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 for i,study:=range []string{"3471","3472"}{var ref receipt;b,e:=os.ReadFile("/tmp/zs-resume/studies/"+study+"/out/result.json");must(e);must(json.Unmarshal(b,&ref));if ref.IndexSize!=68096||ref.TarSize!=30720||ref.LogicalSize!=64<<20{t.Fatal("actual sparse reference",ref)}
  folder:="sparse3467";if i==1{folder="sparse3472"};d:=filepath.Join(root,folder);idx:=filepath.Join(d,"custom-a.idx");tar:=filepath.Join(d,"normalized-a.tar")
  check:=func(v *EROFSView){f,e:=v.OpenFile("/sparse.bin");must(e);n:=f.Info();if n.Size!=ref.LogicalSize||n.Layout!=4{t.Fatal("logical sparse inode",n)};var mapped,zeros int64
   must(v.mapDeviceRange(n,0,n.Size,func(dev uint16,at,off,k int64,zero bool)error{if zero{zeros+=k}else{if dev!=1{return fmt.Errorf("unexpected device")};mapped+=k};return nil}))
   if mapped!=24576||zeros!=n.Size-mapped{t.Fatal("actual sparse mapping",mapped,zeros)}
   h:=sha256.New();z,e:=io.Copy(h,io.NewSectionReader(f,0,n.Size));must(e);if z!=n.Size||fmt.Sprintf("%x",h.Sum(nil))!=ref.LogicalSHA{t.Fatal("exact full logical sparse SHA")}
   src,e:=os.Open(filepath.Join(d,"source/sparse.bin"));must(e);defer src.Close();for _,off:=range []int64{0,8192-7,16<<20-13,16<<20,32<<20,63<<20-17,n.Size-8211,n.Size-29}{k:=min(int64(8191),n.Size-off);a,b:=make([]byte,k),make([]byte,k);x,e:=f.ReadAt(a,off);must(e);y,e:=src.ReadAt(b,off);must(e);if x!=y||sha256.Sum256(a)!=sha256.Sum256(b){t.Fatal("selected sparse range",off)}}
   t.Logf("actual %s logical=%d mapped=%d zero=%d index+tar=%d exact SHA",study,n.Size,mapped,zeros,ref.IndexSize+ref.TarSize)
  }
  p,e:=os.Open(idx);must(e);q,e:=os.Open(tar);must(e);v,e:=OpenEROFSDevices(p,ref.IndexSize,0,0,[]EROFSDeviceSource{{Reader:q,Size:ref.TarSize}});must(e);check(v);must(q.Close());must(p.Close())
  a,e:=s.VolumeImportFile(idx,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);broot,e:=s.VolumeImportFile(tar,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);held,e:=s.VolumeOpenEROFSDevices(a.Volume,a.Gen,0,0,[]EROFSVolumeDevice{{Volume:broot.Volume,Generation:broot.Gen}});must(e);check(held);must(held.Close())
 }
 r,e:=s.Verify(true);must(e);if !r.OK(){t.Fatal(r.Issues)}
}
