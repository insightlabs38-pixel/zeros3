package main
import("context";"crypto/sha256";"encoding/binary";"encoding/json";"errors";"fmt";"os";"path/filepath";"reflect";"sort";"testing")
func TestBacklogNativeMumblingManifestAPI3795(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var fixtures []struct{Name string;Cardinality int;Ref string `json:"reference_sha"`;Positions string `json:"position_sha"`}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3751/out/producer.json");must(e);must(json.Unmarshal(b,&fixtures));if len(fixtures)!=33{t.Fatal("actual fixture count")}
 ctx:=context.Background()
 for _,x:=range fixtures{
  path:=filepath.Join("/workspace/scratch/59970b1bf780/zs-mumbling3751",x.Name);wire,e:=os.ReadFile(filepath.Join(path,"official.bin"));must(e);raw,e:=os.ReadFile(filepath.Join(path,"positions.bin"));must(e)
  if fmt.Sprintf("%x",sha256.Sum256(wire))!=x.Ref||fmt.Sprintf("%x",sha256.Sum256(raw))!=x.Positions{t.Fatal("actual fixture identity")}
  want:=make([]int,0,x.Cardinality);for i:=0;i<len(raw);i+=4{want=append(want,int(binary.LittleEndian.Uint32(raw[i:])))}
  q,e:=OpenMumblingBitmap(ctx,wire);must(e)
  if q.Cardinality()!=x.Cardinality{t.Fatal("cardinality")}
  // Public API owns exact source bytes, caller mutation cannot alter view.
  for i:=range wire{wire[i]=0}
  got:=make([]int,0,x.Cardinality);must(q.Visit(ctx,0,mumblingPositionLimit,func(i int)error{got=append(got,i);return nil}))
  if !reflect.DeepEqual(got,want){t.Fatal("actual membership",x.Name)}
  for _,i:=range want[:min(8,len(want))]{yes,e:=q.Contains(i);must(e);if !yes{t.Fatal("actual selected position")}}
 }
 var small struct{Deleted,Replaced []int;Physical []struct{Location,SHA string;Size int64}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/3754/out/producer.json");must(e);must(json.Unmarshal(b,&small))
 type ref struct{Deleted,Replaced []int}
 var sparse,dense ref
 for name,r:=range map[string]*ref{"sparse":&sparse,"dense":&dense}{b,e=os.ReadFile("/tmp/zs-resume/studies/3757/out/"+name+".json");must(e);must(json.Unmarshal(b,r))}
 var seq struct{RootSHA string `json:"root_sha"`;RootSize int64 `json:"root_size"`}
 b,e=os.ReadFile("/tmp/zs-resume/studies/3758/out/result.json");must(e);must(json.Unmarshal(b,&seq))
 dir:=t.TempDir()
 for _,name:=range []string{"root-1","root-2"}{
  location:="manifest/"+name+".parquet";var expect string;var size int64;for _,f:=range small.Physical{if f.Location==location{expect=f.SHA;size=f.Size}}
  b,e=os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-v4-subset3754",location));must(e)
  if int64(len(b))!=size||fmt.Sprintf("%x",sha256.Sum256(b))!=expect{t.Fatal("actual nested manifest identity")}
  must(os.WriteFile(filepath.Join(dir,name+".parquet"),b,0600))
 }
 b,e=os.ReadFile("/tmp/zs-resume/studies/3758/out/sequential-root.parquet");must(e);if int64(len(b))!=seq.RootSize||fmt.Sprintf("%x",sha256.Sum256(b))!=seq.RootSHA{t.Fatal("actual lineage manifest")};must(os.WriteFile(filepath.Join(dir,"sequential.parquet"),b,0600))
 s,e:=OpenStore(t.TempDir());must(e);defer func(){if s!=nil{s.Close()}}();w,e:=s.fileTreeNew();must(e);_,e=w.SyncDir(dir,"/",FileTreeSyncOptions{Checksum:true,NoXattrs:true});must(e);root,e:=w.Commit();must(e);must(w.Close());must(os.RemoveAll(dir))
 diff:=func(a,b []int)[]int{set:=map[int]bool{};for _,i:=range b{set[i]=true};var out []int;for _,i:=range a{if !set[i]{out=append(out,i)}};return out}
 union:=func(a,b []int)[]int{x:=append(append([]int(nil),a...),b...);sort.Ints(x);return x}
 verify:=func(){
  r,e:=s.FileTreeOpenReader(root.Tree,root.Gen);must(e);defer r.Close()
  cases:=[]struct{path string;rows int;values map[int64][]int}{
   {"/root-1.parquet",1,map[int64][]int{6:nil,7:nil,522:nil}},
   {"/root-2.parquet",33,map[int64][]int{6:small.Deleted,7:small.Replaced,522:union(small.Deleted,small.Replaced)}},
   {"/sequential.parquet",-1,map[int64][]int{6:diff(dense.Deleted,sparse.Deleted),7:diff(dense.Replaced,sparse.Replaced),522:union(dense.Deleted,dense.Replaced)}}}
  for _,c:=range cases{for field,want:=range c.values{
   sort.Ints(want);var got []int;rows:=0
   must(r.VisitIcebergMumblingColumn(ctx,c.path,field,func(row int64,b *MumblingBitmap)error{
    if row!=int64(rows){t.Fatal("ordinal")};rows++
    if row>0||c.path=="/root-1.parquet"{if b!=nil{t.Fatal("unexpected bitmap")};return nil}
    if b==nil||b.Cardinality()!=len(want){t.Fatal("actual bitmap cardinality")}
    return b.Visit(ctx,0,mumblingPositionLimit,func(i int)error{got=append(got,i);return nil})
   }))
   if c.rows>0&&rows!=c.rows||!reflect.DeepEqual(got,want){t.Fatal(c.path,field,rows,len(got),len(want))}
   t.Logf("actual manifest path=%s field=%d rows=%d positions=%d",c.path,field,rows,len(got))
  }}
  if e:=r.VisitIcebergMumblingColumn(ctx,"/root-2.parquet",134,func(int64,*MumblingBitmap)error{return nil});e==nil{t.Fatal("wrong field accepted")}
  cancel,stop:=context.WithCancel(ctx);stop();if e:=r.VisitIcebergMumblingColumn(cancel,"/root-2.parquet",6,func(int64,*MumblingBitmap)error{return nil});!errors.Is(e,context.Canceled){t.Fatal("cancel",e)}
  fail:=errors.New("stop");if e:=r.VisitIcebergMumblingColumn(ctx,"/root-2.parquet",6,func(int64,*MumblingBitmap)error{return fail});!errors.Is(e,fail){t.Fatal("callback stop",e)}
 }
 verify();z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)};path:=s.root;must(s.Close());s=nil;s,e=OpenStore(path);must(e);verify()
}
