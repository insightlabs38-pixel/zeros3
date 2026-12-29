package main
import("encoding/json";"fmt";"os";"os/exec";"path/filepath";"strconv";"testing";"bytes")
func TestBacklogGPTFSCLIHelper3428(t *testing.T){
 if os.Getenv("ZS_GPT_FS3428")!="1"{return};for i,x:=range os.Args{if x=="--"{if os.Args[i+1]=="image"{runImage(os.Args[i+2:])}else{runVolume(os.Args[i+1:])};os.Exit(0)}};os.Exit(2)
}
func TestBacklogNativeGPTFS3428(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type part struct{Index int;Offset,Length int64;Name,SHA string}
 type receipt struct{File string;WireSHA string `json:"wire_sha"`;Sector int64;Partitions []part}
 var m struct{Receipts []receipt};b,e:=os.ReadFile("/tmp/zs-resume/studies/3427/out/result.json");must(e);must(json.Unmarshal(b,&m));if len(m.Receipts)!=2{t.Fatal("actual GPT panel")}
 store:=t.TempDir();s,e:=OpenStore(store);must(e);root:="/workspace/scratch/59970b1bf780/zs-gpt3427"
 var vols []*VolumeRoot
 for _,x:=range m.Receipts{
  p:=filepath.Join(root,x.File);vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);vols=append(vols,vr)
  sum,_,e:=s.VolumeDigest(vr.Volume,vr.Gen);must(e);if fmt.Sprintf("%x",sum)!=x.WireSHA{t.Fatal("actual disk pin")}
  g,e:=s.ImageGPTInspect(vr.Volume,vr.Gen,x.Sector,64<<20);must(e);if len(g.Entries)!=2||g.Generation!=vr.Gen{t.Fatal("actual GPT entries",g)}
  for i,part:=range x.Partitions{q:=g.Entries[i];if q.Index!=part.Index||q.Start!=part.Offset||q.Length!=part.Length||q.Name!=part.Name{t.Fatal("actual partition geometry",q,part)}
   v,e:=s.VolumeOpenExtFSPartition(vr.Volume,vr.Gen,part.Index,0,64<<20);must(e);if v.offset!=part.Offset||v.size!=part.Length||v.sector!=x.Sector||v.owner.Root().Gen!=vr.Gen{t.Fatal("actual partition view")}
   if i==0{n,e:=v.Lookup("/alpha/sparse.bin");must(e);p:=make([]byte,20);_,e=v.ReadInodeAt(n.Inode,p,120);must(e);want:=make([]byte,20);copy(want[3:],[]byte("known prefix"));if !bytes.Equal(p,want){t.Fatal("partition selected file")}}else{n,e:=v.Lookup("/a_link");must(e);p:=make([]byte,n.Size);_,e=v.ReadInodeAt(n.Inode,p,0);must(e);if string(p)!="a_directory/another_file"{t.Fatal("actual ext2 partition link")}}
   must(v.Close())
  }
  wrong:=int64(512);if x.Sector==512{wrong=4096};if v,e:=s.VolumeOpenExtFSPartition(vr.Volume,vr.Gen,1,wrong,64<<20);e==nil{v.Close();t.Fatal("wrong sector accepted")}
  if v,e:=s.VolumeOpenExtFSPartition(vr.Volume,vr.Gen,99,0,64<<20);e==nil{v.Close();t.Fatal("absent partition accepted")}
 }
 must(s.Close())
 call:=func(v *VolumeRoot,cmd string,args ...string)([]byte,error){a:=[]string{"-test.run=^TestBacklogGPTFSCLIHelper3428$","--"};a=append(a,cmd,"-store",store,"-gen",strconv.FormatUint(v.Gen,10));a=append(a,args...);a=append(a,v.Volume);c:=exec.Command(os.Args[0],a...);c.Env=append(os.Environ(),"ZS_GPT_FS3428=1");return c.Output()}
 b,e=call(vols[1],"fs-stat","-partition","2","-path","/a_directory");must(e);var stat struct{Partition int;Sector int64 `json:"sector_bytes"`;Offset int64 `json:"filesystem_offset"`};must(json.Unmarshal(b,&stat));if stat.Partition!=2||stat.Sector!=4096||stat.Offset!=66<<20{t.Fatal("actual CLI exact selected partition",stat)}
 b,e=call(vols[0],"fs-project","-partition","2","-fs-verify");must(e);var projected ExtFSProjectionResult;must(json.Unmarshal(b,&projected));if projected.Tree==""||projected.SourceGeneration!=vols[0].Gen||projected.VerifiedBytes!=191{t.Fatal("actual CLI partition projection",projected)}
 if _,e=call(vols[0],"fs-stat","-partition","1","-fs-offset","4096");e==nil{t.Fatal("ambiguous partition and explicit offset accepted")}
 t.Logf("actual external 512/4096 GPT both exact; two filesystem partition views and CLI project verified=%d bytes",projected.VerifiedBytes)
}
