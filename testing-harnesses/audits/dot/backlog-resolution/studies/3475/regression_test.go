package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"os/exec";"path/filepath";"testing";"time")
func TestBacklogNativeEROFSTarIndex3475(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type receipt struct{IndexSize int64 `json:"index_size"`;TarSize int64 `json:"tar_size"`;IndexSHA string `json:"index_sha"`;TarSHA string `json:"tar_sha"`;LogicalSHA string `json:"logical_sha"`}
 root:="/workspace/scratch/59970b1bf780/zs-erofs3448";s,e:=OpenStore(t.TempDir());must(e);defer s.Close();var uuid [16]byte;u,e:=hex.DecodeString("12345678123456789abcdef012345678");must(e);copy(uuid[:],u)
 for i,id:=range []string{"3471","3472"}{var ref receipt;b,e:=os.ReadFile("/tmp/zs-resume/studies/"+id+"/out/result.json");must(e);must(json.Unmarshal(b,&ref));if ref.IndexSize!=68096||ref.TarSize!=30720{t.Fatal("reference",ref)}
  folder:="sparse3467";if i==1{folder="sparse3472"};d:=filepath.Join(root,folder);p:=filepath.Join(d,"normalized-a.tar");source,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
  opt:=EROFSTarIndexOptions{UUID:uuid,Label:"ZSSPARSE",Epoch:time.Unix(1610000000,0).UTC(),Verify:true,ExpectedSHA256:ref.IndexSHA}
  out,e:=s.VolumeBuildEROFSTarIndex(context.Background(),source.Volume,source.Gen,opt);must(e);if out.IndexSize!=ref.IndexSize||out.SourceSize!=ref.TarSize||out.IndexSHA256!=ref.IndexSHA||out.Source!=source.Volume||out.SourceGeneration!=source.Gen||out.SourceCommitment!=hex.EncodeToString(source.commit[:])||out.LogicalBytes!=(64<<20)+42||out.MappedBytes!=24576+42||out.HoleBytes!=(64<<20)-24576{t.Fatal("exact native sparse index receipt",out)}
  r,e:=s.VolumeOpenReader(out.Index,out.Generation);must(e);dst:=filepath.Join(t.TempDir(),"native.idx");f,e:=os.Create(dst);must(e);h:=sha256.New();n,e:=io.Copy(io.MultiWriter(f,h),io.NewSectionReader(r,0,r.Size()));must(e);must(f.Close());must(r.Close());if n!=ref.IndexSize||fmt.Sprintf("%x",h.Sum(nil))!=ref.IndexSHA{t.Fatal("native index exact wire")}
  ext:=filepath.Join(t.TempDir(),"extract");must(os.Mkdir(ext,0o700));cmd:=exec.Command(filepath.Join(root,"root/usr/bin/fsck.erofs"),"--device="+p,"--extract="+ext,"--no-preserve-owner",dst);log,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("official fsck %v %s",e,log)}
  got,e:=os.ReadFile(filepath.Join(ext,"sparse.bin"));must(e);if i==0{if len(got)!=66068480{t.Fatal("known separate external trailing-hole extractor profile")};got=append(got,make([]byte,(64<<20)-len(got))...)}
  if len(got)!=64<<20||fmt.Sprintf("%x",sha256.Sum256(got))!=ref.LogicalSHA{t.Fatal("external exact sparse value")}
  if i==0{before,e:=s.Volumes();must(e);bad:=opt;bad.ExpectedSHA256=fmt.Sprintf("%064x",uint64(0));if _,e=s.VolumeBuildEROFSTarIndex(context.Background(),source.Volume,source.Gen,bad);e==nil{t.Fatal("mismatched index digest accepted")};after,e:=s.Volumes();must(e);if len(before)!=len(after){t.Fatal("partial index publication")}}
  t.Logf("actual native sparse-aware EROFS index %s exact index=%d source=%d logical=%d mapped=%d holes=%d, source identity pinned",id,out.IndexSize,out.SourceSize,out.LogicalBytes,out.MappedBytes,out.HoleBytes)
 }
 r,e:=s.Verify(true);must(e);if !r.OK(){t.Fatal(r.Issues)}
}
