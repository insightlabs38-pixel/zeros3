package main
import("crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"strings";"testing")
func TestBacklogNativeVMDKParent3382(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var m struct{ParentWire string `json:"parent_wire_sha"`;ParentGuest string `json:"parent_guest_sha"`;ChildWire string `json:"child_wire_sha"`;ChildGuest string `json:"child_guest_sha"`}
 raw,e:=os.ReadFile("/tmp/zs-resume/studies/3381/out/result.json");must(e);must(json.Unmarshal(raw,&m))
 dir:="/workspace/scratch/59970b1bf780/zs-vmdk3381";parent,child:=filepath.Join(dir,"base.vmdk"),filepath.Join(dir,"child.vmdk")
 digest:=func(path string)string{f,e:=os.Open(path);must(e);h:=sha256.New();_,e=io.Copy(h,f);must(e);must(f.Close());return fmt.Sprintf("%x",h.Sum(nil))}
 if digest(parent)!=m.ParentWire||digest(child)!=m.ChildWire{t.Fatal("actual source pins")}
 for _,chain:=range []bool{false,true}{if _,done,e:=imgOpenStates(child,"",chain,false);e==nil{done();t.Fatal("unselected implicit parent accepted")}}
 if _,done,e:=imgOpenStatesSelected(child,"",false,false,parent,strings.Repeat("0",64));e==nil{done();t.Fatal("wrong selected parent digest accepted")}
 sts,done,e:=imgOpenStatesSelected(child,"",false,true,parent,m.ParentWire);must(e);if len(sts)!=2{t.Fatal("parent and child states")}
 for i,want:=range []string{m.ParentGuest,m.ChildGuest}{h:=sha256.New();buf:=make([]byte,65539);for at:=int64(0);at<sts[i].size;{n:=min(int64(len(buf)),sts[i].size-at);must(sts[i].fill(buf[:n],at));h.Write(buf[:n]);at+=n};if fmt.Sprintf("%x",h.Sum(nil))!=want{t.Fatal("actual composed state",i)}}
 ranges,ok,e:=sts[1].since(sts[0]);must(e);if !ok||len(ranges)!=2||ranges[0]!=(VolumeRange{0,65536})||ranges[1]!=(VolumeRange{131072,65536}){t.Fatal("exact dirty range",ranges,ok)}
 done()
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();local:=imgLocal{s}
 r,e:=imgCapture(local,child,ImageCapture{ParentFile:parent,ParentSHA256:m.ParentWire,Original:true,Verify:true});must(e)
 if len(r.States)!=2||len(r.Originals)!=2{t.Fatal("two exact native states/originals",len(r.States),len(r.Originals))}
 for i,want:=range []string{m.ParentWire,m.ChildWire}{o:=r.Originals[i];tmp,e:=os.CreateTemp(t.TempDir(),"original");must(e);note,e:=imgRestoreOriginal(local,o.Volume,o.Generation,tmp);must(e);_,e=tmp.Seek(0,0);must(e);h:=sha256.New();_,e=io.Copy(h,tmp);must(e);must(tmp.Close());if fmt.Sprintf("%x",h.Sum(nil))!=want||!strings.EqualFold(note.SHA256,want){t.Fatal("exact independent original",i)}}
 if digest(parent)!=m.ParentWire||digest(child)!=m.ChildWire{t.Fatal("source mutated")}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
 t.Logf("actual VMDK selected parent and child exact; 4,063,232 inherited, 65,536 explicit zero, 65,536 data; dirty=%v; two exact native originals",ranges)
}
