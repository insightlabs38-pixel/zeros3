package main
import("crypto/sha256";"encoding/binary";"encoding/json";"fmt";"io";"os";"path/filepath";"testing")
type extXattrFlip3405 struct{ r io.ReaderAt; off int64 }
func(r extXattrFlip3405)ReadAt(p []byte,off int64)(int,error){n,e:=r.r.ReadAt(p,off);if r.off>=off&&r.off<off+int64(n){p[r.off-off]^=1};return n,e}
func TestBacklogNativeExtXattr3405(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,Name,SHA string;Inode uint32;Length int}
 type receipt struct{File string;Rows []row}
 var m struct{Receipts []receipt};b,e:=os.ReadFile("/tmp/zs-resume/studies/3404/out/result.json");must(e);must(json.Unmarshal(b,&m));if len(m.Receipts)!=2{t.Fatal("actual external xattr reference")}
 root:="/workspace/scratch/59970b1bf780";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 verify:=func(v *ExtFSView,m receipt){
  paths:=map[string][]row{};for _,r:=range m.Rows{paths[r.Path]=append(paths[r.Path],r)}
  for path,rows:=range paths{x,e:=v.Lookup(path);must(e);attrs,e:=v.Xattrs(x.Inode);must(e);if len(attrs)!=len(rows){t.Fatal("actual xattr count",path,len(attrs),len(rows))}
   for _,r:=range rows{got:=false;for _,a:=range attrs{if a.Name==r.Name{got=true;if len(a.Value)!=r.Length||fmt.Sprintf("%x",sha256.Sum256(a.Value))!=r.SHA{t.Fatal("actual xattr bytes",r.Name)}}};if !got||x.Inode!=r.Inode{t.Fatal("actual xattr identity",r.Name)}}
   tm,e:=x.ModTime();must(e);if m.File=="xattrs.img"&&tm.Unix()!=1610000000{t.Fatal("normalized actual mtime",tm)}
  }
 }
 for _,r:=range m.Receipts{
  p:=filepath.Join(root,"zs-ext-xattr3403",r.File);if r.File=="ext2.raw"{p=filepath.Join(root,"zs-vhd3360",r.File)}
  f,e:=os.Open(p);must(e);st,e:=f.Stat();must(e);v,e:=OpenExtFS(f,st.Size(),0,0);must(e);verify(v,r)
  if r.File=="xattrs.img"{
   n,e:=v.Lookup("/alpha/sparse.bin");must(e);acl:=int64(extLE32(n.raw,104));if acl<=0{t.Fatal("actual external xattr fixture absent")}
   bad,e:=OpenExtFS(extXattrFlip3405{f,acl*v.block+16},st.Size(),0,0);must(e);if _,e=bad.Xattrs(n.Inode);e==nil{t.Fatal("bad external checksum accepted")}
   vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);held,e:=s.VolumeOpenExtFS(vr.Volume,vr.Gen,0,0);must(e);defer held.Close();verify(held,r)
  };must(f.Close());t.Logf("actual %s exact %d xattr values including metadata-sharing controls",r.File,len(r.Rows))
 }
 x:=ExtFSNode{raw:make([]byte,256)};binary.LittleEndian.PutUint32(x.raw[16:],0xfffffffe);binary.LittleEndian.PutUint16(x.raw[128:],32);binary.LittleEndian.PutUint32(x.raw[136:],123456789<<2|1);tm,e:=x.ModTime();must(e);if tm.Unix()!=4294967294||tm.Nanosecond()!=123456789{t.Fatal("extended timestamp",tm)}
}
