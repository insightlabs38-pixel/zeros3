package main
import("crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"sync";"testing";"bytes")
func TestBacklogNativeExtFS3387(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path string; Inode uint32; Kind uint16; Size int64; Links uint16;SHA string}
 type receipt struct{File string;Block int64;Checksum bool;Records []row}
 var ref struct{Receipts []receipt};b,e:=os.ReadFile("/tmp/zs-resume/studies/3386/out/result.json");must(e);must(json.Unmarshal(b,&ref));if len(ref.Receipts)!=3{t.Fatal("actual reference")}
 root:="/workspace/scratch/59970b1bf780";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 verify:=func(v *ExtFSView,m receipt){
  if v.block!=m.Block||v.checksum!=m.Checksum{t.Fatal("geometry",m.File)}
  for _,r:=range m.Records{
   x,e:=v.Lookup(r.Path);must(e);if x.Inode!=r.Inode||x.Mode&0xf000!=r.Kind||x.Size!=r.Size||x.Links!=r.Links{t.Fatal("native namespace differs",r.Path,m.File,x)}
   if r.Kind==0x4000{var got int;must(v.ListDir(x.Inode,func(e ExtFSEntry)error{got++;return nil}));continue}
   h:=sha256.New();buf:=make([]byte,1<<20)
   for at:=int64(0);at<x.Size;{n:=min(int64(len(buf)),x.Size-at);k,e:=v.ReadInodeAt(x.Inode,buf[:n],at);must(e);if int64(k)!=n{t.Fatal("short native read")};h.Write(buf[:n]);at+=n}
   if fmt.Sprintf("%x",h.Sum(nil))!=r.SHA{t.Fatal("native exact file digest",r.Path,m.File)}
   if x.Size>65536{p:=make([]byte,65539);n,e:=v.ReadInodeAt(x.Inode,p,123);if int64(n)!=min(int64(len(p)),x.Size-123)||e!=nil&&e!=io.EOF{t.Fatal("unaligned selected read",r.Path,n,e)}}
  }
  // Parallel readers share bounded immutable metadata caches.
  var wg sync.WaitGroup;for i:=0;i<4;i++{wg.Add(1);go func(){defer wg.Done();for _,r:=range m.Records{if _,e:=v.Lookup(r.Path);e!=nil{t.Error(e)}}}()};wg.Wait()
 }
 for _,m:=range ref.Receipts{
  p:=filepath.Join(root,"zs-extfs3384",m.File);if m.File=="ext2.raw"{p=filepath.Join(root,"zs-vhd3360",m.File)}
  f,e:=os.Open(p);must(e);st,e:=f.Stat();must(e);v,e:=OpenExtFS(f,st.Size(),0,0);must(e);verify(v,m);must(f.Close())
  if m.File=="ext4.img"{
   vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
   held,e:=s.VolumeOpenExtFS(vr.Volume,vr.Gen,0,0);must(e);defer held.Close();verify(held,m)
   // An immutable held generation must not be replaced by the latest mutable head.
   w,e:=s.VolumeOpenWriter(vr.Volume,vr.Gen);must(e);defer w.Close();_,e=w.WriteAt([]byte{0},1024+56);must(e);_,e=w.Commit();must(e)
   if bad,e:=s.VolumeOpenExtFS(vr.Volume,0,0,0);e==nil{bad.Close();t.Fatal("invalid new filesystem magic accepted")}
   x,e:=held.Lookup("/alpha/sparse.bin");must(e);buf:=make([]byte,16);_,e=held.ReadInodeAt(x.Inode,buf,123);must(e);if !bytes.HasPrefix(buf,[]byte("known prefix")){t.Fatal("held old generation changed")}
  }
  t.Logf("actual %s metadata checksums=%v blocks=%d exact %d namespace/file records",m.File,m.Checksum,m.Block,len(m.Records))
 }
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
