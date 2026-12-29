package main
import("crypto/sha256";"encoding/binary";"encoding/json";"fmt";"io";"os";"path/filepath";"strings";"testing";"bytes")
func TestBacklogNativeVMDKStream3380(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type fixture struct{File string;Virtual,Present int64;WireBytes int64 `json:"wire_bytes"`;WireSHA string `json:"wire_sha"`;LogicalSHA string `json:"logical_sha"`;MaxEncoded int64 `json:"max_encoded"`}
 var ff struct{Receipts []fixture};b,e:=os.ReadFile("/tmp/zs-resume/studies/3379/out/result.json");must(e);must(json.Unmarshal(b,&ff));if len(ff.Receipts)!=2{t.Fatal("producer count")}
 root:="/workspace/scratch/59970b1bf780";base:=filepath.Join(root,"zs-vmdk3379");s,e:=OpenStore(t.TempDir());must(e);defer s.Close();local:=imgLocal{s}
 for _,m:=range ff.Receipts{
  p:=filepath.Join(base,m.File);f,e:=os.Open(p);must(e);h:=sha256.New();n,e:=io.Copy(h,f);must(e);must(f.Close());if n!=m.WireBytes||fmt.Sprintf("%x",h.Sum(nil))!=m.WireSHA{t.Fatal("producer wire pin",m.File)}
  st,done,e:=imgOpenStates(p,"",false,true);must(e);if len(st)!=1||st[0].size!=m.Virtual||st[0].file.format()!="vmdk-stream"{t.Fatal("actual compressed format")}
  h=sha256.New();buf:=make([]byte,1<<20)
  for at:=int64(0);at<m.Virtual;{n:=min(int64(len(buf)),m.Virtual-at);must(st[0].fill(buf[:n],at));h.Write(buf[:n]);at+=n}
  if fmt.Sprintf("%x",h.Sum(nil))!=m.LogicalSHA{t.Fatal("actual guest digest",m.File)}
  source:=filepath.Join(root,"zs-qemu-images3364","guest.raw");if m.File=="stream-small.vmdk"{source=filepath.Join(root,"zs-vhd3360","ext2.raw")}
  q,e:=os.Open(source);must(e)
  for _,off:=range []int64{1,65530,131071,m.Virtual-100000}{a:=make([]byte,65539);z:=make([]byte,len(a));must(st[0].fill(a,off));_,e=q.ReadAt(z,off);must(e);if !bytes.Equal(a,z){t.Fatal("partial compressed read",off)}}
  must(q.Close());done()
  r,e:=imgCapture(local,p,ImageCapture{Original:true,Verify:true});must(e);if len(r.States)!=1||len(r.Originals)!=1{t.Fatal("native capture")}
  o:=r.Originals[0];tmp,e:=os.CreateTemp(t.TempDir(),"original");must(e);note,e:=imgRestoreOriginal(local,o.Volume,o.Generation,tmp);must(e);_,e=tmp.Seek(0,0);must(e);h=sha256.New();_,e=io.Copy(h,tmp);must(e);must(tmp.Close());if fmt.Sprintf("%x",h.Sum(nil))!=m.WireSHA||!strings.EqualFold(note.SHA256,m.WireSHA){t.Fatal("exact original")}
  t.Logf("actual %s compressed guest=%d present=%d wire=%d largest=%d exact guest, partial and original",m.File,m.Virtual,m.Present,m.WireBytes,m.MaxEncoded)
 }
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
 seed,e:=os.ReadFile(filepath.Join(base,"stream-small.vmdk"));must(e)
 for name,edit:=range map[string]func([]byte){"checksum":func(b []byte){gd:=binary.LittleEndian.Uint64(b[56:]);gt:=binary.LittleEndian.Uint32(b[gd*512:]);off:=uint64(binary.LittleEndian.Uint32(b[uint64(gt)*512:]))*512;n:=uint64(binary.LittleEndian.Uint32(b[off+8:]));b[off+12+n-1]^=1},"trailing":func(b []byte){gd:=binary.LittleEndian.Uint64(b[56:]);gt:=binary.LittleEndian.Uint32(b[gd*512:]);off:=uint64(binary.LittleEndian.Uint32(b[uint64(gt)*512:]))*512;n:=binary.LittleEndian.Uint32(b[off+8:]);binary.LittleEndian.PutUint32(b[off+8:],n+1)}}{b:=append([]byte(nil),seed...);edit(b);f:=filepath.Join(t.TempDir(),name+".vmdk");must(os.WriteFile(f,b,0600));if _,done,e:=imgOpenStates(f,"vmdk",false,false);e==nil{done();t.Fatal("invalid compressed frame accepted",name)}}
}
