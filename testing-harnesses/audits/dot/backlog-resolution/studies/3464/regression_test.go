package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"io/fs";"os";"os/exec";"path/filepath";"testing";"time")
func TestBacklogNativeEROFSWriter3464(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var ref struct{Size,MetadataBytes,SourceBytes int64;WireSHA string `json:"wire_sha"`}
 // Explicit snake_case for independent reference byte counts.
 var wire struct{Size int64;MetadataBytes int64 `json:"metadata_bytes"`;SourceBytes int64 `json:"source_bytes"`;WireSHA string `json:"wire_sha"`}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3463/out/result.json");must(e);must(json.Unmarshal(b,&wire));ref.Size,ref.MetadataBytes,ref.SourceBytes,ref.WireSHA=wire.Size,wire.MetadataBytes,wire.SourceBytes,wire.WireSHA;if ref.Size!=8224768||ref.SourceBytes!=3189832{t.Fatal("actual source reference")}
 d:="/workspace/scratch/59970b1bf780/zs-erofs3448";src:=filepath.Join(d,"source");store:=t.TempDir();s,e:=OpenStore(store);must(e)
 tree,e:=s.fileTreeNew();must(e);defer tree.Close();_,e=tree.SyncDir(src,"/",FileTreeSyncOptions{Checksum:true});must(e)
 epoch:=time.Unix(1610000000,0).UTC();zero:=uint32(0)
 must(filepath.WalkDir(src,func(p string,d fs.DirEntry,e error)error{if e!=nil{return e};rel,e:=filepath.Rel(src,p);if e!=nil{return e};if rel=="."{rel=""};return tree.SetAttr("/"+filepath.ToSlash(rel),FileTreeAttr{UID:&zero,GID:&zero,Mtime:&epoch})}))
 root,e:=tree.Commit();must(e);must(tree.Close());var uuid [16]byte;u,e:=hex.DecodeString("12345678123456789abcdef012345678");must(e);copy(uuid[:],u)
 opts:=EROFSBuildOptions{UUID:uuid,Label:"ZSCORE1",Epoch:epoch,Verify:true,ExpectedSHA256:ref.WireSHA}
 out,e:=s.FileTreeBuildEROFS(context.Background(),root.Tree,root.Gen,opts);must(e);if out.Size!=ref.Size||out.MetadataBytes!=ref.MetadataBytes||out.SourceBytes!=ref.SourceBytes||out.SHA256!=ref.WireSHA||out.NamedBytes==0||out.Hardlinks!=1||out.ExternalLinks!=0{t.Fatal("exact writer receipt",out)}
 before,e:=s.Volumes();must(e);bad:=opts;bad.ExpectedSHA256=fmt.Sprintf("%064x",uint64(0));if _,e=s.FileTreeBuildEROFS(context.Background(),root.Tree,root.Gen,bad);e==nil{t.Fatal("wrong independent digest published")};after,e:=s.Volumes();must(e);if len(before)!=len(after){t.Fatal("failed image published")}
 must(s.FileTreeDelete(root.Tree));must(s.Close());s,e=OpenStore(store);must(e);defer s.Close()
 reader,e:=s.VolumeOpenReader(out.Volume,out.Generation);must(e);defer reader.Close();p:=filepath.Join(t.TempDir(),"native-erofs.img");f,e:=os.Create(p);must(e);h:=sha256.New();n,e:=io.Copy(io.MultiWriter(f,h),io.NewSectionReader(reader,0,reader.Size()));must(e);must(f.Close());if n!=ref.Size||fmt.Sprintf("%x",h.Sum(nil))!=ref.WireSHA{t.Fatal("native image after source retirement")}
 ext:=filepath.Join(t.TempDir(),"ext");must(os.Mkdir(ext,0o700));cmd:=exec.Command(filepath.Join(d,"root/usr/bin/fsck.erofs"),"--extract="+ext,"--xattrs","--no-preserve-owner",p);log,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("actual official fsck extraction: %v %s",e,log)}
 must(filepath.WalkDir(src,func(p string,x fs.DirEntry,e error)error{if e!=nil{return e};rel,e:=filepath.Rel(src,p);if e!=nil{return e};q:=filepath.Join(ext,rel);if x.Type()&fs.ModeSymlink!=0{a,e:=os.Readlink(p);if e!=nil{return e};b,e:=os.Readlink(q);if e!=nil{return e};if a!=b{return fmt.Errorf("symlink %s differs",rel)};return nil};if x.IsDir(){_,e=os.Stat(q);return e};a,e:=os.ReadFile(p);if e!=nil{return e};b,e:=os.ReadFile(q);if e!=nil{return e};if sha256.Sum256(a)!=sha256.Sum256(b){return fmt.Errorf("file %s differs",rel)};return nil}))
 r,e:=s.Verify(true);must(e);if !r.OK(){t.Fatal(r.Issues)}
 t.Logf("actual native EROFS writer exact independent wire=%s logical=%d metadata=%d source=%d named=%d copied=%d paths=%d",out.SHA256,out.Size,out.MetadataBytes,out.SourceBytes,out.NamedBytes,out.CopiedBytes,out.Files+out.Directories+out.Symlinks+out.Hardlinks)
}
