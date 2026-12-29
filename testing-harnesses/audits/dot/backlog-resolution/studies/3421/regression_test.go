package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeUnwritten3421(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var m struct{WireSHA string `json:"wire_sha"`;ControlledSHA string `json:"controlled_sha"`;LogicalSHA string `json:"logical_sha"`;UnwrittenBytes int64 `json:"unwritten_bytes"`;PhysicalStart int64 `json:"physical_start"`}
 raw,e:=os.ReadFile("/tmp/zs-resume/studies/3418/out/result.json");must(e);must(json.Unmarshal(raw,&m))
 root:="/workspace/scratch/59970b1bf780/zs-ext-unwritten3418";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 for _,f:=range []string{"unwritten.img","unwritten-nonzero.img"}{
  p:=filepath.Join(root,f);b,e:=os.ReadFile(p);must(e);want:=m.WireSHA;if f=="unwritten-nonzero.img"{want=m.ControlledSHA;if b[m.PhysicalStart*4096]!=0x95{t.Fatal("physical control absent")}}
  if fmt.Sprintf("%x",sha256.Sum256(b))!=want{t.Fatal("actual source pin",f)}
  v,e:=OpenExtFS(bytes.NewReader(b),int64(len(b)),0,0);must(e);n,e:=v.Lookup("/empty");must(e);if n.Size!=m.UnwrittenBytes{t.Fatal("actual uninitialized extent size")}
  out:=make([]byte,n.Size);_,e=v.ReadInodeAt(n.Inode,out,0);must(e);if fmt.Sprintf("%x",sha256.Sum256(out))!=m.LogicalSHA{t.Fatal("unwritten bytes exposed")}
  var unwritten int64;must(v.mapRange(n,0,n.Size/v.block,func(k,n,p int64,zero bool)error{if !zero{t.Fatal("unwritten not marked zero")};unwritten+=n*v.block;return nil}));if unwritten!=m.UnwrittenBytes{t.Fatal("unwritten extent coverage")}
  vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);res,e:=s.ProjectExtFS(vr.Volume,vr.Gen,ExtFSProjectionOptions{Verify:true});must(e);r,e:=s.FileTreeOpenReader(res.Tree,res.Generation);must(e);fr,e:=r.Open("/empty");must(e);var stored int64;must(fr.Extents(func(x FileTreeExtent)error{stored+=x.Len;return nil}));if stored!=0||fr.Info.Size!=m.UnwrittenBytes{t.Fatal("unwritten physical allocated bytes aliased",stored)}
  _,e=fr.ReadAt(out,0);must(e);if fmt.Sprintf("%x",sha256.Sum256(out))!=m.LogicalSHA{t.Fatal("projected unwritten logical bytes")};must(r.Close())
  t.Logf("actual %s logical uninitialized bytes=%d, exact zero and FileTree stored bytes=%d",f,unwritten,stored)
 }
}
