package main
import("crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"sort";"strings";"testing";"bytes")
type extCount3392 struct{r io.ReaderAt; bytes,calls int64;flip int64}
func(r *extCount3392)ReadAt(p []byte,off int64)(int,error){n,e:=r.r.ReadAt(p,off);r.bytes+=int64(n);r.calls++;if r.flip>=off&&r.flip<off+int64(n){p[r.flip-off]^=1};return n,e}
func TestBacklogNativeExtHTree3392(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type receipt struct{File string;WireSHA string `json:"wire_sha"`;Names int;NameSHA string `json:"name_sha"`;FragmentSHA string `json:"fragment_sha"`;FragmentInode uint32 `json:"fragment_inode"`;DirectoryInode uint32 `json:"directory_inode"`}
 var m struct{Receipt receipt};b,e:=os.ReadFile("/tmp/zs-resume/studies/3390/out/result.json");must(e);must(json.Unmarshal(b,&m));q:=m.Receipt
 p:=filepath.Join("/workspace/scratch/59970b1bf780/zs-extfs3390","extent-htree.img");f,e:=os.Open(p);must(e);defer f.Close();st,e:=f.Stat();must(e);h:=sha256.New();_,e=io.Copy(h,f);must(e);if fmt.Sprintf("%x",h.Sum(nil))!=q.WireSHA{t.Fatal("actual producer pin")}
 counts:=&extCount3392{r:f,flip:-1};v,e:=OpenExtFS(counts,st.Size(),0,0);must(e)
 verify:=func(v *ExtFSView){
  d,e:=v.Lookup("/bigdir");must(e);if d.Inode!=q.DirectoryInode||d.Flags&0x1000==0{t.Fatal("actual indexed directory")}
  var names []string;must(v.ListDir(d.Inode,func(x ExtFSEntry)error{if x.Node.Size!=0||x.Node.Mode&0xf000!=0x8000{t.Fatal("actual dir type")};names=append(names,string(x.Name));return nil}));sort.Strings(names)
  if len(names)!=q.Names||fmt.Sprintf("%x",sha256.Sum256([]byte(strings.Join(names,"\n"))))!=q.NameSHA{t.Fatal("actual full indexed name set")}
  for _,name:=range []string{"entry-000000.dat","entry-000768.dat","entry-001535.dat"}{x,e:=v.Lookup("/bigdir/"+name);must(e);if x.Size!=0{t.Fatal("actual selected lookup")}}
  if _,e:=v.Lookup("/bigdir/absent");e==nil{t.Fatal("absent name accepted")}
  x,e:=v.Lookup("/fragmented.bin");must(e);if x.Inode!=q.FragmentInode{t.Fatal("actual extent inode")};h:=sha256.New();buf:=make([]byte,65539)
  for at:=int64(0);at<x.Size;{n:=min(int64(len(buf)),x.Size-at);k,e:=v.ReadInodeAt(x.Inode,buf[:n],at);must(e);if int64(k)!=n{t.Fatal("short extent read")};h.Write(buf[:n]);at+=n}
  if fmt.Sprintf("%x",h.Sum(nil))!=q.FragmentSHA{t.Fatal("actual depth1 extent digest")}
 }
 verify(v)
 x,e:=v.Lookup("/fragmented.bin");must(e);before:=counts.bytes;buf:=make([]byte,15);_,e=v.ReadInodeAt(x.Inode,buf,4090);must(e);if !bytes.Equal(buf[6:],make([]byte,9))||counts.bytes-before>1<<20{t.Fatal("selected sparse boundary",counts.bytes-before)}
 t.Logf("actual HTree %d exact names, extent depth1 full SHA, selected boundary bytes=%d",q.Names,counts.bytes-before)
 // A local owned overlay flips one checked index byte; the always-read-only
 // view refuses the selected directory, not every other file in the image.
 d,e:=v.Lookup("/bigdir");must(e);var physical int64=-1;must(v.mapRange(d,0,1,func(k,n,p int64,zero bool)error{physical=p*v.block;return nil}));if physical<0{t.Fatal("root block")}
 bad,e:=OpenExtFS(&extCount3392{r:f,flip:physical+28},st.Size(),0,0);must(e);if e=bad.ListDir(d.Inode,func(ExtFSEntry)error{return nil});e==nil{t.Fatal("bad HTree accepted")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);snap,e:=s.VolumeOpenExtFS(vr.Volume,vr.Gen,0,0);must(e);defer snap.Close();verify(snap)
}
