package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"io";"io/fs";"os";"path/filepath";"testing")
func TestBacklogNativeSquashFS3523(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Name,Source,Codec string;Block,Paths int64;WireSHA string `json:"wire_sha"`};var refs struct{Rows []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3511/out/result.json");must(e);must(json.Unmarshal(b,&refs));type ns struct{Path string;Xattrs map[string]string};var nsref struct{Namespace []ns};b,e=os.ReadFile("/tmp/zs-resume/studies/3448/out/result.json");must(e);must(json.Unmarshal(b,&nsref));expected:=map[string]map[string]string{};for _,n:=range nsref.Namespace{expected[n.Path]=n.Xattrs};base:="/workspace/scratch/59970b1bf780";d:=filepath.Join(base,"zs-squashfs3511");s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 for _,x:=range refs.Rows{p:=filepath.Join(d,x.Name+"-a.sqfs");vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
  v,e:=s.VolumeOpenSquashFS(vr.Volume,vr.Gen,0,0);must(e);root:=filepath.Join(base,"zs-erofs3448",x.Source);var count,logical int64;var a,bid,c,did uint64
  must(filepath.WalkDir(root,func(p string,z fs.DirEntry,e error)error{if e!=nil{return e};rel,e:=filepath.Rel(root,p);if e!=nil{return e};if rel=="."{rel=""}else{count++};name:="/"+filepath.ToSlash(rel);n,e:=v.Lookup(name);if e!=nil{return e};st,e:=os.Lstat(p);if e!=nil{return e};if n.Mode!=uint16(st.Mode().Perm())||n.UID!=0||n.GID!=0||n.Mtime!=1610000000{return fmt.Errorf("metadata differs %s",name)}
   attrs,e:=v.Xattrs(n);if e!=nil{return e};want:=expected[rel];if rel=="repeat-copy.bin"{want=expected["repeat.bin"]};if len(attrs)!=len(want){return fmt.Errorf("actual xattr count %s",name)};for _,x:=range attrs{if fmt.Sprintf("%x",sha256.Sum256(x.Value))!=want[x.Name]{return fmt.Errorf("actual xattr value %s",name)}};if !z.Type().IsRegular()&&z.IsDir(){if n.Type!=1&&n.Type!=8{return fmt.Errorf("directory %s",name)}}else if z.Type()&fs.ModeSymlink!=0{a,e:=os.Readlink(p);if e!=nil||n.Target!=a{return fmt.Errorf("symlink %s",name)}}else{
    f,e:=v.OpenFile(name);if e!=nil{return e};h:=sha256.New();k,e:=io.CopyBuffer(h,io.NewSectionReader(f,0,n.Size),make([]byte,int(x.Block)));if e!=nil{return e};src,e:=os.Open(p);if e!=nil{return e};defer src.Close();hh:=sha256.New();nk,e:=io.Copy(hh,src);if e!=nil||k!=nk||fmt.Sprintf("%x",h.Sum(nil))!=fmt.Sprintf("%x",hh.Sum(nil)){return fmt.Errorf("actual file %s",name)};logical+=k
    for _,off:=range []int64{min(n.Size-1,x.Block-3),n.Size/2,max(int64(0),n.Size-31)}{if off<0||off>=n.Size{continue};size:=min(int64(8191),n.Size-off);p,q:=make([]byte,size),make([]byte,size);m,e:=f.ReadAt(p,off);if e!=nil{return e};z,e:=src.ReadAt(q,off);if e!=nil||m!=z||sha256.Sum256(p)!=sha256.Sum256(q){return fmt.Errorf("selected file %s",name)}}
   }
   if rel=="large.bin"{a=n.Ref};if rel=="nested/hard.bin"{bid=n.Ref};if rel=="repeat.bin"{c=n.Ref};if rel=="same.bin"{did=n.Ref};return nil
  }))
  if count!=x.Paths||a==0||a!=bid||c==did{t.Fatal("actual inode identity",x.Name,count,a,bid,c,did)}
  // Existing selected view must retain the exact old generation.
  w,e:=s.VolumeOpenWriter(vr.Volume,vr.Gen);must(e);_,e=w.WriteAt([]byte{0},0);must(e);_,e=w.Commit();must(e);must(w.Close());if bad,e:=s.VolumeOpenSquashFS(vr.Volume,0,0,0);e==nil{bad.Close();t.Fatal("invalid superblock accepted")};if n,e:=v.Lookup("/large.bin");e!=nil||n.Ref!=a{t.Fatal("retained source",n,e)};must(v.Close())
  t.Logf("actual %s paths=%d logical-path-bytes=%d all file hashes and selected reads exact",x.Name,count,logical)
 };z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
}

func TestBacklogNativeSquashXZStreams3523(t *testing.T){
 type row struct{XZSHA string `json:"xz_sha"`;RawSHA string `json:"raw_sha"`;XZSize int `json:"xz_size"`;RawSize int `json:"raw_size"`}
 var r struct{Rows []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3514/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&r);e!=nil{t.Fatal(e)}
 var more struct{Profiles []struct{Profile string;Rows []row}};b,e=os.ReadFile("/tmp/zs-resume/studies/3519/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&more);e!=nil{t.Fatal(e)}
 maps:=map[string][]row{"orig-xz128k":r.Rows};for _,p:=range more.Profiles{if p.Profile=="xz-sparse64k"{maps[p.Profile]=p.Rows}}
 magic:=[]byte{0xfd,0x37,0x7a,0x58,0x5a,0};seen:=0
 for name,rows:=range maps{raw,e:=os.ReadFile("/workspace/scratch/59970b1bf780/zs-squashfs3511/"+name+"-a.sqfs");if e!=nil{t.Fatal(e)}
 for _,x:=range rows{var p []byte;for at:=0;at<len(raw);{i:=bytes.Index(raw[at:],magic);if i<0{break};i+=at;if x.XZSize<=len(raw)-i&&fmt.Sprintf("%x",sha256.Sum256(raw[i:i+x.XZSize]))==x.XZSHA{p=raw[i:i+x.XZSize];break};at=i+1};if p==nil{t.Fatal("actual XZ stream not found",x.XZSHA)};out,e:=squashXZ(p,x.RawSize);if e!=nil||len(out)!=x.RawSize||fmt.Sprintf("%x",sha256.Sum256(out))!=x.RawSHA{t.Fatal("actual XZ stream",x.XZSHA,e)};seen++
  for _,at:=range []int{8,len(p)-12,12+int(p[12]+1)*4+7}{if at>=len(p){continue};bad:=bytes.Clone(p);bad[at]^=1;if _,e:=squashXZ(bad,x.RawSize);e==nil{t.Fatal("altered own stream accepted",at)}}
  if _,e:=squashXZ(p,x.RawSize-1);e==nil{t.Fatal("decoded limit not enforced")};if _,e:=squashXZ(append(bytes.Clone(p),0),x.RawSize);e==nil{t.Fatal("trailing XZ byte accepted")}
 }};if seen!=50{t.Fatal("actual stream count",seen)}
}
