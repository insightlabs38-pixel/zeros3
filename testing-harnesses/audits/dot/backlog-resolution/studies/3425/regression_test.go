package main
import("crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeInlineProjection3425(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,SHA string;Size int64;Inline bool}
 var m struct{Rows []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3417/out/result.json");must(e);must(json.Unmarshal(b,&m))
 var secondary struct{WireSHA string `json:"wire_sha"`;Rows map[string]uint32};b,e=os.ReadFile("/tmp/zs-resume/studies/3424/out/result.json");must(e);must(json.Unmarshal(b,&secondary))
 root:="/workspace/scratch/59970b1bf780";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 p:=filepath.Join(root,"zs-ext-inline-secondary3424/secondary.img");vol,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);sum,_,e:=s.VolumeDigest(vol.Volume,vol.Gen);must(e);if fmt.Sprintf("%x",sum)!=secondary.WireSHA{t.Fatal("actual controlled source pin")}
 v,e:=s.VolumeOpenExtFS(vol.Volume,vol.Gen,0,0);must(e);defer v.Close();d,e:=v.Lookup("/tiny");must(e);if d.Size!=76{t.Fatal("actual second inline directory region absent")};names:=map[string]uint32{};must(v.ListDir(d.Inode,func(x ExtFSEntry)error{names[string(x.Name)]=x.Node.Inode;return nil}));for k,n:=range secondary.Rows{if names[k]!=n{t.Fatal("exact second region inode",k)}}
 res,e:=s.ProjectExtFS(vol.Volume,vol.Gen,ExtFSProjectionOptions{Verify:true});must(e)
 expected:=int64(0);for _,x:=range m.Rows{if x.Inline{expected+=x.Size}};if res.InlineBytes!=expected||res.Hardlinks!=1||res.Xattrs!=0||res.HoleBytes<0||res.VerifiedBytes!=res.LogicalBytes{t.Fatal("inline projection receipt",res,expected)}
 r,e:=s.FileTreeOpenReader(res.Tree,res.Generation);must(e);defer r.Close()
 for _,x:=range m.Rows{f,e:=r.Open(x.Path);must(e);b:=make([]byte,x.Size);if len(b)>0{_,e=f.ReadAt(b,0);must(e)};if fmt.Sprintf("%x",sha256.Sum256(b))!=x.SHA{t.Fatal("actual inline projected bytes",x.Path)};a,e:=r.Xattrs(x.Path);must(e);if len(a)!=0{t.Fatal("internal system.data incorrectly projected")}}
 a,e:=r.Stat("/f0");must(e);c,e:=r.Stat("/tiny/c");must(e);if a.Ino!=c.Ino||a.Nlink!=2||c.Size!=0{t.Fatal("secondary region projected hardlink")}
 long,e:=r.Stat("/longlink");must(e);if len(long.Target)!=100{t.Fatal("long inline link not retained")}
 t.Logf("actual inline projection inline=%d mapped=%d holes=%d verified=%d, second inline directory region and hardlink exact",res.InlineBytes,res.DataMapped,res.HoleBytes,res.VerifiedBytes)
}
