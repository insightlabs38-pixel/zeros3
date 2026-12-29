package main
import("crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"strings";"testing")
func TestBacklogNativeEROFSCompact3461(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,Kind,SHA,Target string;Mode uint16;Size int64;Xattrs map[string]string}
 var expected struct{Namespace []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3448/out/result.json");must(e);must(json.Unmarshal(b,&expected));want:=map[string]row{};for _,r:=range expected.Namespace{want[r.Path]=r}
 type pcl struct{Physical int64;Encoded,Length,Margin,Kind int;SHA string}
 var ref struct{PclusterCount int `json:"pcluster_count"`;MaxDecoded int `json:"max_decoded"`;SelectedClusters map[string][]pcl `json:"selected_clusters"`};b,e=os.ReadFile("/tmp/zs-resume/studies/3460/out/result.json");must(e);must(json.Unmarshal(b,&ref));if ref.PclusterCount!=165||ref.MaxDecoded!=830845{t.Fatal("actual source reference")}
 check:=func(v *EROFSView){seen:=map[string]bool{};var walk func(uint64,string)
  walk=func(nid uint64,path string){n,e:=v.Node(nid);must(e);kind:=n.Mode&0xf000;if path!=""{r,ok:=want[path];if !ok||seen[path]||n.Mode&0xfff!=r.Mode{t.Fatal("namespace",path,n,r)};seen[path]=true;a,e:=v.Xattrs(nid);must(e);if len(a)!=len(r.Xattrs){t.Fatal("xattr count",path)};for _,z:=range a{if fmt.Sprintf("%x",sha256.Sum256(z.Value))!=r.Xattrs[z.Name]{t.Fatal("xattr",path,z.Name)}}
   if kind==0x8000||kind==0xa000{f:=&EROFSFile{v:v,node:n};h:=sha256.New();k,e:=io.Copy(h,io.NewSectionReader(f,0,n.Size));must(e);w:=r.SHA;if kind==0xa000{w=fmt.Sprintf("%x",sha256.Sum256([]byte(r.Target)))};if k!=n.Size||fmt.Sprintf("%x",h.Sum(nil))!=w{t.Fatal("exact native compressed bytes",path)}}
  };if kind==0x4000{must(v.ListDir(nid,func(d EROFSDirEntry)error{walk(d.NID,strings.TrimPrefix(path+"/"+d.Name,"/"));return nil}))}}
  walk(v.root,"");if len(seen)!=len(want){t.Fatal("actual path scope",len(seen))}
  f,e:=v.OpenFile("/repeat.bin");must(e);src,e:=os.Open("/workspace/scratch/59970b1bf780/zs-erofs3448/source/repeat.bin");must(e);defer src.Close()
  for _,off:=range []int64{0,4093,131071,830845-17,830845,1048576-8193}{p:=make([]byte,8193);q:=make([]byte,len(p));n,e:=f.ReadAt(p,off);must(e);m,e:=src.ReadAt(q,off);must(e);if n!=m||sha256.Sum256(p)!=sha256.Sum256(q){t.Fatal("exact selected compressed range",off)}}
 }
 d:="/workspace/scratch/59970b1bf780/zs-erofs3448";p:=filepath.Join(d,"lz4-1.img");f,e:=os.Open(p);must(e);defer f.Close();st,e:=f.Stat();must(e);v,e:=OpenEROFS(f,st.Size(),0,0);must(e)
 for _,rows:=range ref.SelectedClusters{for _,r:=range rows{if r.Kind!=1{continue};raw:=make([]byte,r.Encoded);must(v.read(raw,r.Physical+int64(r.Margin)));out:=make([]byte,r.Length);must(erofsLZ4Target(raw,out,true));if fmt.Sprintf("%x",sha256.Sum256(out))!=r.SHA{t.Fatal("external modern LZ4 cluster exact",r.Physical)}}}
 legacy,e:=os.Open(filepath.Join(d,"legacy-1.img"));must(e);defer legacy.Close();ls,e:=legacy.Stat();must(e);old,e:=OpenEROFS(legacy,ls.Size(),0,0);must(e);check(old)
 check(v);s,e:=OpenStore(t.TempDir());must(e);defer s.Close();vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);held,e:=s.VolumeOpenEROFS(vr.Volume,vr.Gen,0,0);must(e);defer held.Close();check(held)
 t.Logf("actual modern EROFS exact %d paths, %d physical clusters, max decoded=%d, selected boundary, retained volume and legacy compatibility",len(want),ref.PclusterCount,ref.MaxDecoded)
 r,e:=s.Verify(true);must(e);if !r.OK(){t.Fatal(r.Issues)}
}
