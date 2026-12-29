package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"path/filepath";"testing")
type backlogVerityChanged3478 struct{r io.ReaderAt}
func(c backlogVerityChanged3478)ReadAt(p []byte,off int64)(int,error){n,e:=c.r.ReadAt(p,off);if off==0&&n>0{p[0]^=1};return n,e}
func TestBacklogNativeVerity3478(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Name,Data,Salt string;DataSize int64 `json:"data_size"`;DataBlock int64 `json:"data_block"`;HashBlock int64 `json:"hash_block"`;RootHash string `json:"root_hash"`;HashFile string `json:"hash_file"`;HashSize int64 `json:"hash_size"`;HashSHA string `json:"hash_sha"`}
 var refs struct{Rows []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3476/out/result.json");must(e);must(json.Unmarshal(b,&refs));if len(refs.Rows)!=10{t.Fatal("actual producer scope")}
 base:="/workspace/scratch/59970b1bf780";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 for j,m:=range refs.Rows{p:=filepath.Join(base,m.Data);hpath:=filepath.Join(base,"zs-verity3476",m.HashFile);var salt []byte;if m.Salt!="-"{salt,e=hex.DecodeString(m.Salt);must(e)};opts:=VerityOptions{DataBlock:m.DataBlock,HashBlock:m.HashBlock,Salt:salt,ExpectedRoot:m.RootHash}
  source,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);out,e:=s.VolumeBuildVerity(context.Background(),source.Volume,source.Gen,opts);must(e);if out.RootHash!=m.RootHash||out.HashSize!=m.HashSize||out.DataSize!=m.DataSize||out.HashedBytes!=m.DataSize{t.Fatal("native root/tree receipt",m.Name,out)}
  if m.HashSize==0{if out.HashVolume!=""{t.Fatal("one-block extra hash root")}}else{h,e:=s.VolumeOpenReader(out.HashVolume,out.HashGeneration);must(e);z:=sha256.New();n,e:=io.Copy(z,io.NewSectionReader(h,0,h.Size()));must(e);must(h.Close());if n!=m.HashSize||fmt.Sprintf("%x",z.Sum(nil))!=m.HashSHA{t.Fatal("exact official hash tree wire",m.Name,m.Salt)}}
  native,e:=s.VolumeOpenVerity(source.Volume,source.Gen,out.HashVolume,out.HashGeneration,opts);must(e);defer native.Close()
  f,e:=os.Open(p);must(e);h,e:=os.Open(hpath);must(e);raw,e:=OpenVerityView(f,m.DataSize,h,m.HashSize,opts);must(e)
  for _,off:=range []int64{0,m.DataBlock-3,m.DataSize/2,m.DataSize-17}{if off>=m.DataSize{continue};k:=min(int64(8191),m.DataSize-off);a,b,c:=make([]byte,k),make([]byte,k),make([]byte,k);n,e:=native.ReadAt(a,off);must(e);n2,e:=raw.ReadAt(b,off);must(e);n3,e:=f.ReadAt(c,off);must(e);if int64(n)!=k||n!=n2||n!=n3||!bytes.Equal(a,b)||!bytes.Equal(a,c){t.Fatal("verified selected range",m.Name,off)}}
  if j==0{
   change,e:=OpenVerityView(backlogVerityChanged3478{f},m.DataSize,h,m.HashSize,opts);must(e);q:=bytes.Repeat([]byte{0xfe},32);n,e:=change.ReadAt(q,0);if e==nil||n!=0||!bytes.Equal(q,bytes.Repeat([]byte{0xfe},32)){t.Fatal("unverified data returned")}
   bad:=opts;bad.ExpectedRoot=fmt.Sprintf("%064x",uint64(0));before,e:=s.Volumes();must(e);if _,e=s.VolumeBuildVerity(context.Background(),source.Volume,source.Gen,bad);e==nil{t.Fatal("wrong expected root published")};after,e:=s.Volumes();must(e);if len(before)!=len(after){t.Fatal("failed tree publication")}
   w,e:=s.VolumeOpenWriter(source.Volume,source.Gen);must(e);defer w.Close();orig:=make([]byte,1);_,e=f.ReadAt(orig,0);must(e);orig[0]^=1;_,e=w.WriteAt(orig,0);must(e);latest,e:=w.Commit();must(e);old:=make([]byte,32);_,e=native.ReadAt(old,0);must(e);changed,e:=s.VolumeOpenVerity(source.Volume,latest.Gen,out.HashVolume,out.HashGeneration,opts);must(e);defer changed.Close();if _,e=changed.ReadAt(make([]byte,32),0);e==nil{t.Fatal("different immutable source matched old verity root")}
  }
  must(h.Close());must(f.Close());t.Logf("actual %s salt=%t data=%d hash=%d root exact selected proof",m.Name,len(salt)>0,m.DataSize,m.HashSize)
 }
 r,e:=s.Verify(true);must(e);if !r.OK(){t.Fatal(r.Issues)}
}
