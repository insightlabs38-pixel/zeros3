package main
import("bytes";"context";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeFSVeritySparse3554(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Name,Algorithm,Salt,Digest string;Block int64;Size int64;SourceSHA string `json:"source_sha"`};var ref struct{Rows []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3499/out/result.json");must(e);must(json.Unmarshal(b,&ref));for _,x:=range append([]row(nil),ref.Rows...){if x.Name=="sparse"&&x.Block==4096{x.Name="dense-copy";ref.Rows=append(ref.Rows,x)}}
 base:="/workspace/scratch/59970b1bf780/zs-fsverity3499";s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e);_,e=w.SyncDir(filepath.Join(base,"source"),"/",FileTreeSyncOptions{Checksum:true});must(e);root,e:=w.Commit();must(e);must(w.Close())
 for _,x:=range ref.Rows{if x.Block!=4096||x.Name!="sparse"&&x.Name!="dense-copy"&&x.Name!="go"&&x.Name!="model"&&x.Name!="one"&&x.Name!="empty"{continue};salt,e:=hex.DecodeString(x.Salt);must(e);opts:=FSVerityOptions{Algorithm:x.Algorithm,BlockSize:x.Block,Salt:salt,ExpectedDigest:x.Digest}
  a,e:=s.fileTreeBuildFSVerityStock3554(context.Background(),root.Tree,root.Gen,"/"+x.Name,opts);must(e);b,e:=s.FileTreeBuildFSVerity(context.Background(),root.Tree,root.Gen,"/"+x.Name,opts);must(e);if a.Descriptor!=b.Descriptor||a.Digest!=b.Digest||b.Digest!=x.Digest||a.SHA256!=b.SHA256||b.SHA256!=x.SourceSHA||a.HashSize!=b.HashSize||b.DataReadBytes+b.ZeroDigestBytes!=x.Size{t.Fatal("exact stock/external sparse verity",x.Name,a,b)}
  if x.Name=="sparse"&&(b.ZeroDigestBytes==0||b.DataReadBytes>=x.Size/10){t.Fatal("actual sparse hole reuse",b)};if x.Name=="go"&&b.ZeroDigestBytes!=0{t.Fatal("unexpected dense Go hole claim",b)}
  if a.HashSize>0{r,e:=s.VolumeOpenReader(a.HashVolume,a.HashGeneration);must(e);q,e:=s.VolumeOpenReader(b.HashVolume,b.HashGeneration);must(e);for at:=int64(0);at<r.Size();{n:=min(int64(1<<20),r.Size()-at);x,y:=make([]byte,n),make([]byte,n);_,e=r.ReadAt(x,at);must(e);_,e=q.ReadAt(y,at);must(e);if !bytes.Equal(x,y){t.Fatal("exact tree wire")};at+=n};must(r.Close());must(q.Close())}
  t.Logf("actual %s %s salt=%t size=%d read=%d zero-leaf=%d exact stock/external",x.Name,x.Algorithm,len(salt)>0,x.Size,b.DataReadBytes,b.ZeroDigestBytes)
 }
}
