package main
import("crypto/sha256";"encoding/json";"fmt";"os";"os/exec";"path/filepath";"sort";"strconv";"strings";"testing")
func TestBacklogExtFSProjectCLIHelper3413(t *testing.T){
 if os.Getenv("ZS_EXTFS_PROJECT3413")!="1"{return};for i,x:=range os.Args{if x=="--"{runVolume(os.Args[i+1:]);os.Exit(0)}};os.Exit(2)
}
func TestBacklogNativeExtProjectionCLI3413(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 base:="/workspace/scratch/59970b1bf780";store:=t.TempDir();s,e:=OpenStore(store);must(e)
 small,e:=s.VolumeImportFile(filepath.Join(base,"zs-ext-xattr3403/xattrs.img"),VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
 large,e:=s.VolumeImportFile(filepath.Join(base,"zs-ext-htree3400/large-index.img"),VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);must(s.Close())
 call:=func(cmd,path,vol string,gen uint64,extra ...string)([]byte,error){args:=[]string{"-test.run=^TestBacklogExtFSProjectCLIHelper3413$","--",cmd,"-store",store,"-gen",strconv.FormatUint(gen,10),"-path",path};args=append(args,extra...);args=append(args,vol);c:=exec.Command(os.Args[0],args...);c.Env=append(os.Environ(),"ZS_EXTFS_PROJECT3413=1");return c.Output()}
 b,e:=call("fs-project","/alpha",small.Volume,small.Gen,"-fs-verify");must(e);var a ExtFSProjectionResult;must(json.Unmarshal(b,&a));if a.Tree==""||a.Generation!=1||a.ExternalLinks!=1||a.Xattrs==0||a.VerifiedBytes!=a.LogicalBytes{t.Fatal("actual CLI projection receipt",a)}
 b,e=call("fs-project","/bigdir",large.Volume,large.Gen);must(e);var big ExtFSProjectionResult;must(json.Unmarshal(b,&big));if big.Tree==""||big.Files!=9000||big.Directories!=1||big.LogicalBytes!=0{t.Fatal("large actual HTree projection receipt",big)}
 // The combined existing filesystem CLI still supports a native indexed lookup.
 b,e=call("fs-stat","/bigdir/long-entry-"+strings.Repeat("x",181)+"00002327",large.Volume,large.Gen);must(e)
 var stat struct{Node ExtFSNode};must(json.Unmarshal(b,&stat));if stat.Node.Size!=0||stat.Node.Inode==0{t.Fatal("existing indexed CLI stat")}
 s,e=OpenStore(store);must(e);defer s.Close()
 r,e:=s.FileTreeOpenReader(a.Tree,a.Generation);must(e);defer r.Close()
 x,e:=r.Xattrs("/sparse.bin");must(e);if len(x)!=3{t.Fatal("projected exact attributes",len(x))};link,e:=r.Stat("/symlink");must(e);if link.Target!="../beta/go"{t.Fatal("projected symlink target")}
 rr,e:=s.FileTreeOpenReader(big.Tree,big.Generation);must(e);defer rr.Close();rows,e:=rr.ReadDir("/");must(e);var names []string;for _,x:=range rows{names=append(names,strings.TrimPrefix(x.Path,"/"))};sort.Strings(names)
 var m struct{Receipt struct{NameSHA string `json:"name_sha"`}};z,e:=os.ReadFile("/tmp/zs-resume/studies/3400/out/result.json");must(e);must(json.Unmarshal(z,&m));if len(names)!=9000||fmt.Sprintf("%x",sha256.Sum256([]byte(strings.Join(names,"\n"))))!=m.Receipt.NameSHA{t.Fatal("actual native FileTree names")}
 t.Logf("actual CLI sparse subtree logical=%d named=%d verified=%d xattrs=%d, multi-level HTree projected %d names exactly",a.LogicalBytes,a.NamedBytes,a.VerifiedBytes,a.Xattrs,len(names))
}
