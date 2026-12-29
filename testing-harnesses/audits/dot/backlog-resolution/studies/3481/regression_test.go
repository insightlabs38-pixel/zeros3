package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"path/filepath";"slices";"testing";"time")
func TestBacklogNativeVeritySparse3481(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Name,Salt string;RootHash string `json:"root_hash"`;HashSHA string `json:"hash_sha"`;HashSize int64 `json:"hash_size"`}
 var full,aligned struct{Rows []row;Offset,Length int64}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3479/out/result.json");must(e);must(json.Unmarshal(b,&full));b,e=os.ReadFile("/tmp/zs-resume/studies/3482/out/result.json");must(e);must(json.Unmarshal(b,&aligned));if aligned.Offset!=123||aligned.Length!=(64<<20)-4096||len(full.Rows)!=2||len(aligned.Rows)!=2{t.Fatal("actual source scope")}
 var dense struct{Rows []row};b,e=os.ReadFile("/tmp/zs-resume/studies/3476/out/result.json");must(e);must(json.Unmarshal(b,&dense))
 base:="/workspace/scratch/59970b1bf780";s,e:=OpenStore(t.TempDir());must(e);defer s.Close();sparse,e:=s.VolumeImportFile(filepath.Join(base,"zs-erofs3448/sparse3472/source/sparse.bin"),VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);d,e:=s.VolumeImportFile(filepath.Join(base,"zs-erofs3448/compact-1.img"),VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
 run:=func(name string,source *VolumeRoot,opts VerityOptions,ref row){var stock,candidate []time.Duration;var actualRead,actualZero int64
  check:=func(r VerityBuildResult){if r.RootHash!=ref.RootHash||r.HashSize!=ref.HashSize{t.Fatal("native verity root",name,r)};h,e:=s.VolumeOpenReader(r.HashVolume,r.HashGeneration);must(e);z:=sha256.New();n,e:=io.Copy(z,io.NewSectionReader(h,0,h.Size()));must(e);must(h.Close());if n!=ref.HashSize||fmt.Sprintf("%x",z.Sum(nil))!=ref.HashSHA{t.Fatal("native exact official hash tree",name)};must(s.VolumeDelete(r.HashVolume))}
  for j:=0;j<3;j++{for k:=0;k<2;k++{which:=(j+k)%2;a:=time.Now();var out VerityBuildResult;var e error;if which==0{out,e=s.volumeBuildVerityStock3481(context.Background(),source.Volume,source.Gen,opts);stock=append(stock,time.Since(a))}else{out,e=s.VolumeBuildVerity(context.Background(),source.Volume,source.Gen,opts);candidate=append(candidate,time.Since(a));actualRead,actualZero=out.DataReadBytes,out.ZeroDigestBytes;if actualRead+actualZero!=out.DataSize||out.HashedBytes!=out.DataSize{t.Fatal("exact byte accounting",out)}};must(e);check(out)}}
  if name!="dense"&&(actualRead<=0||actualRead>8*4096||actualZero==0){t.Fatal("actual native sparse control not effective",name,actualRead,actualZero)}
  slices.Sort(stock);slices.Sort(candidate);t.Logf("actual %s salt=%t native data read=%d zero digest bytes=%d full median=%s sparse median=%s; stock=%v sparse=%v",name,len(opts.Salt)>0,actualRead,actualZero,stock[1],candidate[1],stock,candidate)
 }
 makeOpts:=func(r row,off,n int64)VerityOptions{var salt []byte;if r.Salt!="-"{var e error;salt,e=hex.DecodeString(r.Salt);must(e)};return VerityOptions{Offset:off,Length:n,DataBlock:4096,HashBlock:4096,Salt:salt,ExpectedRoot:r.RootHash}}
 for _,r:=range full.Rows{run("sparse",sparse,makeOpts(r,0,0),r)};for _,r:=range aligned.Rows{run("unaligned",sparse,makeOpts(r,aligned.Offset,aligned.Length),r)}
 for _,r:=range dense.Rows{if r.Name=="compact"{run("dense",d,makeOpts(r,0,0),r)}}
 z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
}
