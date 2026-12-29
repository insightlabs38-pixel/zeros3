package main
import("bytes";"encoding/json";"io";"os";"os/exec";"strconv";"strings";"testing")
func TestBacklogExtFSCLIHelper3393(t *testing.T){
 if os.Getenv("ZS_EXTFS_CLI3393")!="1"{return};for i,x:=range os.Args{if x=="--"{runVolume(os.Args[i+1:]);os.Exit(0)}};os.Exit(2)
}
func TestBacklogNativeExtFSCLI3393(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 store:=t.TempDir();s,e:=OpenStore(store);must(e);f,e:=os.Open("/workspace/scratch/59970b1bf780/zs-extfs3384/ext4.img");must(e);st,e:=f.Stat();must(e)
 // Actual selected filesystem begin is not volume offset zero.
 r,e:=s.VolumeImport(io.MultiReader(bytes.NewReader(make([]byte,4096)),f),st.Size()+4096,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);must(f.Close());must(s.Close())
 run:=func(cmd,path string,extra ...string)([]byte,error){args:=[]string{"-test.run=^TestBacklogExtFSCLIHelper3393$","--",cmd,"-store",store,"-gen",strconv.FormatUint(r.Gen,10),"-fs-offset","4096","-fs-length",strconv.FormatInt(st.Size(),10),"-path",path};args=append(args,extra...);args=append(args,r.Volume);c:=exec.Command(os.Args[0],args...);c.Env=append(os.Environ(),"ZS_EXTFS_CLI3393=1");return c.Output()}
 b,e:=run("fs-stat","/alpha/sparse.bin");must(e);var stat struct{Volume string;Generation uint64;Node ExtFSNode};must(json.Unmarshal(b,&stat));if stat.Volume!=r.Volume||stat.Generation!=r.Gen||stat.Node.Size!=7<<20{t.Fatal("exact CLI stat",string(b))}
 b,e=run("fs-list","/alpha");must(e);names:=map[string]ExtFSNode{};for _,line:=range bytes.Split(bytes.TrimSpace(b),[]byte("\n")){var q struct{Name string;NameBytes []byte `json:"name_bytes"`;Node ExtFSNode;Generation uint64};must(json.Unmarshal(line,&q));if string(q.NameBytes)!=q.Name||q.Generation!=r.Gen{t.Fatal("name or generation encoding")};names[q.Name]=q.Node}
 if len(names)!=4||names["hardlink"].Links!=2||names["symlink"].Mode&0xf000!=0xa000{t.Fatal("actual CLI entries",names)}
 b,e=run("fs-read","/alpha/sparse.bin","-offset","120","-length","20");must(e);want:=make([]byte,20);copy(want[3:],[]byte("known prefix"));if !bytes.Equal(b,want){t.Fatal("exact CLI selected bytes",b)}
 b,e=run("fs-read","/alpha/symlink");must(e);if string(b)!="../beta/go"{t.Fatal("link followed or wrong target",string(b))}
 if _,e=run("fs-read","/alpha","-length","1");e==nil{t.Fatal("directory read accepted")}
 if _,e=run("fs-stat","/alpha","-endpoint","http://127.0.0.1:1");e==nil{t.Fatal("remote unsupported mode accepted")}
 if _,e=run("fs-stat","/missing");e==nil{t.Fatal("absent path accepted")}
 t.Logf("actual ext4 partition offset 4096, native CLI stat/list/read %d entries and sparse range; exact symlink target %s",len(names),strings.TrimSpace(string(b)))
}
