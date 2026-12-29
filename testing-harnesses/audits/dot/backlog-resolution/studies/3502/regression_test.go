package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"path/filepath";"strings";"testing")
type backlogFSVerityChanged3502 struct{r io.ReaderAt}
func(c backlogFSVerityChanged3502)ReadAt(p []byte,off int64)(int,error){n,e:=c.r.ReadAt(p,off);if off==0&&n>0{p[0]^=1};return n,e}
func TestBacklogNativeFSVerity3502(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Name,Source,Algorithm,Salt,Digest,Tree,Descriptor string;Size,Block int64;SourceSHA string `json:"source_sha"`;TreeSize int64 `json:"tree_size"`;TreeSHA string `json:"tree_sha"`;DescriptorSHA string `json:"descriptor_sha"`}
 var refs struct{Rows []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3499/out/result.json");must(e);must(json.Unmarshal(b,&refs));if len(refs.Rows)!=64{t.Fatal("actual producer profile count")}
 base:="/workspace/scratch/59970b1bf780/zs-fsverity3499";s,e:=OpenStore(t.TempDir());must(e);defer s.Close();tree,e:=s.fileTreeNew();must(e);_,e=tree.SyncDir(filepath.Join(base,"source"),"/",FileTreeSyncOptions{Checksum:true});must(e);root,e:=tree.Commit();must(e);must(tree.Close());var samples int
 for i,x:=range refs.Rows{salt,e:=hex.DecodeString(x.Salt);must(e);o:=FSVerityOptions{Algorithm:x.Algorithm,BlockSize:x.Block,Salt:salt,ExpectedDigest:x.Digest};p:="/"+x.Name
  out,e:=s.FileTreeBuildFSVerity(context.Background(),root.Tree,root.Gen,p,o);must(e);desc,e:=os.ReadFile(filepath.Join(base,x.Descriptor));must(e);if !bytes.Equal(out.Descriptor[:],desc)||out.Digest!=x.Digest||out.SHA256!=x.SourceSHA||out.HashSize!=x.TreeSize||out.Size!=x.Size||out.Commitment!=fmt.Sprintf("%x",root.Commitment()){t.Fatal("actual exact descriptor and flat digest",x.Name,out)}
  var h *VolumeReader;if out.HashVolume!=""{h,e=s.VolumeOpenReader(out.HashVolume,out.HashGeneration);must(e);hh:=sha256.New();n,e:=io.Copy(hh,io.NewSectionReader(h,0,h.Size()));must(e);if n!=x.TreeSize||fmt.Sprintf("%x",hh.Sum(nil))!=x.TreeSHA{t.Fatal("actual exact tree wire",x.Name)};must(h.Close())}else if x.TreeSize!=0{t.Fatal("missing tree")}
  v,e:=s.FileTreeOpenFSVerity(root.Tree,root.Gen,p,out.HashVolume,out.HashGeneration,out.Descriptor,out.Digest);must(e);src,e:=os.Open(x.Source);must(e)
  if x.Size==0{if n,e:=v.ReadAt(make([]byte,1),0);n!=0||e!=io.EOF{t.Fatal("empty exact EOF",n,e)}}else{for _,off:=range []int64{0,min(x.Size-1,x.Block-1),x.Size/2,max(int64(0),x.Size-17)}{n:=min(int64(137),x.Size-off);a,b:=make([]byte,n),make([]byte,n);aa,e:=v.ReadAt(a,off);must(e);bb,e:=src.ReadAt(b,off);must(e);if aa!=bb||!bytes.Equal(a,b){t.Fatal("selected verified bytes",x.Name,off)};samples++}}
  must(v.Close())
  if i==8||x.Name=="model"&&x.Algorithm=="sha256"&&x.Block==4096&&x.Salt==""{var tr io.ReaderAt;var hr *os.File;if x.TreeSize>0{hr,e=os.Open(filepath.Join(base,x.Tree));must(e);tr=hr};bad,e:=OpenFSVerityView(backlogFSVerityChanged3502{src},x.Size,tr,x.TreeSize,out.Descriptor,out.Digest);must(e);if n,e:=bad.ReadAt(make([]byte,1),0);n!=0||e==nil{t.Fatal("changed owned data returned")};if hr!=nil{must(hr.Close())}}
  must(src.Close())
  if i==0{bad:=out.Descriptor;bad[250]=1;sum:=sha256.Sum256(bad[:]);if q,e:=s.FileTreeOpenFSVerity(root.Tree,root.Gen,p,out.HashVolume,out.HashGeneration,bad,hex.EncodeToString(sum[:]));e==nil{q.Close();t.Fatal("reserved descriptor accepted")}}
  if x.Name=="erofs"&&x.Algorithm=="sha256"&&x.Block==4096&&x.Salt==""{o.ExpectedDigest=strings.Repeat("0",64);before,e:=s.Volumes();must(e);if q,e:=s.FileTreeBuildFSVerity(context.Background(),root.Tree,root.Gen,p,o);e==nil{t.Fatal("wrong digest",q)};after,e:=s.Volumes();must(e);if len(before)!=len(after){t.Fatal("partial hash volume published")}}
 }
 z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)};t.Logf("actual external profiles=%d exact SHA256 flat and portable descriptor/tree, selected samples=%d",len(refs.Rows),samples)
}
