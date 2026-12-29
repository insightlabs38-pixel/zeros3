package main

import (
 "crypto/sha256"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestBacklogNativeVMDK3375(t *testing.T) {
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type fixture struct{ File string;Virtual,Present,Zero,Absent int64;WireBytes int64 `json:"wire_bytes"`;WireSHA string `json:"wire_sha"`;LogicalSHA string `json:"logical_sha"` }
 var ff struct{Receipts []fixture}
 p:="/workspace/scratch/59970b1bf780/zs-vmdk3377"
 raw,e:=os.ReadFile("/tmp/zs-resume/studies/3377/out/result.json");must(e);must(json.Unmarshal(raw,&ff));if len(ff.Receipts)!=4{t.Fatal("fixture count")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();local:=imgLocal{s}
 for _,m:=range ff.Receipts {
  filename:=filepath.Join(p,m.File);f,e:=os.Open(filename);must(e);h:=sha256.New();n,e:=io.Copy(h,f);must(e);must(f.Close());if n!=m.WireBytes||fmt.Sprintf("%x",h.Sum(nil))!=m.WireSHA{t.Fatal("producer wire pin",m.File)}
  st,done,e:=imgOpenStates(filename,"",false,true);must(e)
  if len(st)!=1||st[0].size!=m.Virtual{t.Fatal("guest geometry",m.File)}
  var present int64;h=sha256.New();buf:=make([]byte,1<<20);z:=make([]byte,1<<20)
  must(st[0].walk(0,m.Virtual,func(x imgExt)error{for off:=int64(0);off<x.n;{n:=min(x.n-off,int64(len(buf)));if x.kind==volData{if e:=x.file.read(buf[:n],x.host+off);e!=nil{return e};h.Write(buf[:n]);present+=n}else{h.Write(z[:n])};off+=n};return nil}))
  if present!=m.Present||fmt.Sprintf("%x",h.Sum(nil))!=m.LogicalSHA{t.Fatal("guest independent proof",m.File,present,m.Present)}
  done();t.Logf("actual %s guest=%d present=%d zero-marker=%d absent=%d exact",m.File,m.Virtual,present,m.Zero,m.Absent)
  if m.File=="ext2.vmdk"||m.File=="producer-zero.vmdk"{
   r,e:=imgCapture(local,filename,ImageCapture{Original:true,Verify:true});must(e)
   if len(r.States)!=1||len(r.Originals)!=1{t.Fatal("native capture",m.File)}
   o:=r.Originals[0];tmp,e:=os.CreateTemp(t.TempDir(),"original");must(e);note,e:=imgRestoreOriginal(local,o.Volume,o.Generation,tmp);must(e);_,e=tmp.Seek(0,0);must(e);h=sha256.New();_,e=io.Copy(h,tmp);must(e);must(tmp.Close());if fmt.Sprintf("%x",h.Sum(nil))!=m.WireSHA||!strings.EqualFold(note.SHA256,m.WireSHA){t.Fatal("original restore mismatch",m.File)}
   t.Logf("actual %s native verified original=%d",m.File,m.WireBytes)
  }
 }
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
 // Defensive validation controls, based only on this public local fixture.
 seed,e:=os.ReadFile(filepath.Join(p,"ext2.vmdk"));must(e)
 for name,edit:=range map[string]func([]byte){"dirty":func(b []byte){b[72]=1},"parent":func(b []byte){i:=strings.Index(string(b),"parentCID=ffffffff");copy(b[i:],[]byte("parentCID=12345678"))},"bad-geometry":func(b []byte){binary.LittleEndian.PutUint64(b[20:],3)},"split-redundant-map":func(b []byte){gd:=binary.LittleEndian.Uint64(b[56:]);gt:=binary.LittleEndian.Uint32(b[gd*512:]);binary.LittleEndian.PutUint32(b[uint64(gt)*512:],0)},"compressed":func(b []byte){binary.LittleEndian.PutUint32(b[8:],0x10003)}}{b:=append([]byte(nil),seed...);edit(b);f:=filepath.Join(t.TempDir(),name+".vmdk");must(os.WriteFile(f,b,0600));if _,done,e:=imgOpenStates(f,"vmdk",false,false);e==nil{done();t.Fatal("invalid fixture accepted",name)}}
}
