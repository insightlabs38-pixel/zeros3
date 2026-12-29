package main
import("encoding/json";"fmt";"io";"os";"path/filepath";"strings";"testing")
type extRouteCount3401 struct{r io.ReaderAt; bytes,calls int64}
func(r *extRouteCount3401)ReadAt(p []byte,off int64)(int,error){n,e:=r.r.ReadAt(p,off);r.bytes+=int64(n);r.calls++;return n,e}
func TestBacklogNativeExtRoute3401(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var hashes struct{Controls []struct{Version byte;Length int;Major,Minor string};Seed []uint32 `json:"seed_words"`}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3394/out/result.json");must(e);must(json.Unmarshal(b,&hashes));if len(hashes.Seed)!=4||len(hashes.Controls)!=48{t.Fatal("external hash controls")}
 seed:=[4]uint32{hashes.Seed[0],hashes.Seed[1],hashes.Seed[2],hashes.Seed[3]}
 names:=[]string{"a","été","漢字",strings.Repeat("x",31),strings.Repeat("x",32),strings.Repeat("x",33),"prefix-"+strings.Repeat("é",43),strings.Repeat("z",255)}
 for i,x:=range hashes.Controls{name:=names[i%len(names)];a,b,ok:=extDirHash([]byte(name),x.Version,seed);if !ok||len(name)!=x.Length||fmt.Sprintf("%08x",a)!=x.Major||fmt.Sprintf("%08x",b)!=x.Minor{t.Fatal("external hash mismatch",x.Version,name,a,b)}}
 var coll struct{Pair []string};b,e=os.ReadFile("/tmp/zs-resume/studies/3396/out/result.json");must(e);must(json.Unmarshal(b,&coll));if len(coll.Pair)!=2{t.Fatal("actual collision pair")}
 root:="/workspace/scratch/59970b1bf780";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 type panel struct{file,dir string;names []string;wantLeaves int}
 panels:=[]panel{
  {"zs-extfs3390/extent-htree.img","/bigdir",[]string{"entry-000000.dat","entry-000768.dat","entry-001535.dat"},12},
  {"zs-ext-collision3396/collision.img","/d15",coll.Pair,4},
  {"zs-ext-htree3400/large-index.img","/bigdir",[]string{"long-entry-"+strings.Repeat("x",181)+"00000000","long-entry-"+strings.Repeat("x",181)+"00001194","long-entry-"+strings.Repeat("x",181)+"00002327"},0},
 }
 for _,p:=range panels{
  path:=filepath.Join(root,p.file);f,e:=os.Open(path);must(e);st,e:=f.Stat();must(e);raw,e:=OpenExtFS(f,st.Size(),0,0);must(e);expected:=map[string]uint32{};for _,n:=range p.names{x,e:=raw.Lookup(p.dir+"/"+n);must(e);expected[n]=x.Inode};must(f.Close())
  vr,e:=s.VolumeImportFile(path,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);v,e:=s.VolumeOpenExtFS(vr.Volume,vr.Gen,0,0);must(e);defer v.Close()
  cr:=&extRouteCount3401{r:v.r};v.r=cr
  x,e:=v.Lookup(p.dir);must(e);if x.Flags&0x1000==0{t.Fatal("actual HTree flags")}
  before:=cr.bytes;y,e:=v.Lookup(p.dir+"/"+p.names[0]);must(e);proof:=cr.bytes-before;if y.Inode!=expected[p.names[0]]{t.Fatal("initial exact lookup")}
  plan:=v.routeCache[x.Inode];if plan==nil||p.wantLeaves!=0&&len(plan.leaves)!=p.wantLeaves||p.wantLeaves==0&&len(plan.leaves)<500{t.Fatal("actual verified retained route missing",p.file)}
  var total int64
  for _,n:=range p.names{before=cr.bytes;y,e=v.Lookup(p.dir+"/"+n);must(e);delta:=cr.bytes-before;if y.Inode!=expected[n]||delta>=proof{t.Fatal("lookup route not selective/exact",p.file,delta,proof)};total+=delta}
  before=cr.bytes;if _,e=v.Lookup(p.dir+"/not-present");e==nil{t.Fatal("false positive")};negative:=cr.bytes-before;if negative>=proof{t.Fatal("negative not selective",negative,proof)}
  t.Logf("actual %s leaves=%d initial full proof=%d bytes, %d exact retained positive=%d bytes, negative=%d",p.file,len(plan.leaves),proof,len(p.names),total,negative)
  if p.wantLeaves==12{fallback,e:=s.VolumeOpenExtFS(vr.Volume,vr.Gen,0,0);must(e);fallback.hashFlags=0;z,e:=fallback.Lookup(p.dir+"/"+p.names[0]);must(e);if z.Inode!=expected[p.names[0]]||len(fallback.routeCache)!=0{t.Fatal("unsupported hash profile fallback")};must(fallback.Close())
   mismatch,e:=s.VolumeOpenExtFS(vr.Volume,vr.Gen,0,0);must(e);mismatch.hashSeed[0]^=1;z,e=mismatch.Lookup(p.dir+"/"+p.names[0]);must(e);if z.Inode!=expected[p.names[0]]||len(mismatch.routeCache)!=0{t.Fatal("semantic route disagreement fallback")};must(mismatch.Close())}
 }
}
