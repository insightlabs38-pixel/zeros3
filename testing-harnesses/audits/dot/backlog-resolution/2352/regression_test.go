package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "slices"
 "sort"
 "testing"
 "time"
)
type vpQuery2352 struct{Route []int;Top map[string][]int;Truth []int}
type vpLayout2352 struct{Name string;PageSHA []string;DirectorySHA string;Results []vpQuery2352}
type vpFixture2352 struct{BaseSHA,QuerySHA string;Layouts []vpLayout2352}
type vpScore2352 struct{id int;d int64}
func TestBacklogNativeVectorAppend2352(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 sha:=func(p []byte)string{return fmt.Sprintf("%x",sha256.Sum256(p))}
 fdir:="/workspace/scratch/59970b1bf780/zs-fashion2350/tree-fixtures"
 read:=func(n string)[]byte{p,e:=os.ReadFile(filepath.Join(fdir,n));must(e);return p}
 var m vpFixture2352;mr:=read("manifest.json");if sha(mr)!="296b956f8f96ee21c85c3a11f9b7031e4cf7e4d834fa591ff9341fb1892f6e5e"{t.Fatal("pinned fixture")};must(json.Unmarshal(mr,&m))
 source,queries:=read("source.bin"),read("queries.bin")
 const page=16384;const row=788;const coords=784
 if len(source)!=10000*coords||sha(source)!=m.BaseSHA||len(queries)!=25*coords||sha(queries)!=m.QuerySHA{t.Fatal("source identities")}
 if len(m.Layouts)!=3||m.Layouts[0].Name!="base"{t.Fatal("layouts")}
 data,dir:=map[string][]byte{},map[string][]byte{}
 for _,l:=range m.Layouts{
  data[l.Name]=read(l.Name+".bin");dir[l.Name]=read(l.Name+".cent")
  if len(data[l.Name])!=len(l.PageSHA)*page||len(dir[l.Name])!=len(l.PageSHA)*coords*2||sha(dir[l.Name])!=l.DirectorySHA{t.Fatal("layout geometry")}
  for i,pin:=range l.PageSHA{if sha(data[l.Name][i*page:(i+1)*page])!=pin{t.Fatal("page digest")}}
 }
 write:=func(w *FileTree,name string,b []byte){f,e:=w.OpenFile(name,os.O_CREATE|os.O_TRUNC|os.O_WRONLY,0644);must(e);n,e:=f.WriteAt(b,0);must(e);if n!=len(b){t.Fatal("short file write")};must(f.Close())}
 get:=func(rd *FileTreeReader,name string,n int)[]byte{f,e:=rd.Open(name);must(e);p:=make([]byte,n);g,e:=f.ReadAt(p,0);if e!=nil&&e!=io.EOF{must(e)};if g!=len(p){t.Fatal("short rooted read")};g,e=f.ReadAt(make([]byte,1),int64(n));if g!=0||e!=io.EOF{t.Fatal("file geometry",name,g,e)};return p}
 pname:=func(i int)string{return fmt.Sprintf("/pages/%04d",i)}
 check:=func(s *Store,r *FileTreeRoot,l vpLayout2352,query bool){
  rd,e:=s.FileTreeOpenReader(r.Tree,r.Gen);must(e);defer rd.Close();must(rd.Check())
  idx:=get(rd,"/centroid",len(dir[l.Name]));if sha(idx)!=l.DirectorySHA{t.Fatal("atomic directory proof")}
  seen:=make([]bool,len(l.PageSHA)*20)
  for i,pin:=range l.PageSHA{p:=get(rd,pname(i),page);if sha(p)!=pin{t.Fatal("complete rooted page proof")};var sums [coords]uint16
   for j:=0;j<20;j++{b:=p[j*row:(j+1)*row];id:=int(binary.LittleEndian.Uint32(b));if id>=len(seen)||seen[id]||!bytes.Equal(b[4:],source[id*coords:(id+1)*coords]){t.Fatal("complete original row")};seen[id]=true;for k,x:=range b[4:]{sums[k]+=uint16(x)}}
   for k,v:=range sums{if v!=binary.LittleEndian.Uint16(idx[(i*coords+k)*2:]){t.Fatal("derived centroid")}}
  }
  for _,x:=range seen{if !x{t.Fatal("missing row")}}
  if !query{return}
  var returned int;recall:=map[int]int{}
  for qi,q:=range l.Results{
   src:=queries[qi*coords:(qi+1)*coords];route:=make([]vpScore2352,len(l.PageSHA))
   for i:=range route{var d int64;for j,x:=range src{v:=int64(binary.LittleEndian.Uint16(idx[(i*coords+j)*2:]))-int64(20)*int64(x);d+=v*v};route[i]=vpScore2352{i,d}}
   sort.Slice(route,func(i,j int)bool{if route[i].d==route[j].d{return route[i].id<route[j].id};return route[i].d<route[j].d})
   var ranks []vpScore2352
   for j,pg:=range q.Route{if pg!=route[j].id{t.Fatal("actual directory route")};p:=get(rd,pname(pg),page);returned+=len(p);if sha(p)!=l.PageSHA[pg]{t.Fatal("selected proof")}
    for k:=0;k<20;k++{b:=p[k*row:(k+1)*row];var d int64;for i,x:=range src{y:=int64(b[4+i])-int64(x);d+=y*y};ranks=append(ranks,vpScore2352{int(binary.LittleEndian.Uint32(b)),d})}
    if j+1==8||j+1==16||j+1==32{r:=slices.Clone(ranks);sort.Slice(r,func(i,j int)bool{if r[i].d==r[j].d{return r[i].id<r[j].id};return r[i].d<r[j].d});ids:=make([]int,10);for i:=range ids{ids[i]=r[i].id;if slices.Contains(q.Truth,ids[i]){recall[j+1]++}};if !slices.Equal(ids,q.Top[fmt.Sprint(j+1)]){t.Fatal("exact selected top order")}}
   }
  }
  t.Logf("layout=%s native_query_bytes=%d queries=%d recall_counts=%v",l.Name,returned,len(l.Results),recall)
 }
 // Base is shared as one exactly rooted native bundle across the independent arms.
 s,e:=OpenStore(t.TempDir());must(e);r,e:=s.FileTreeCreate();must(e)
 w,e:=s.FileTreeOpen(r.Tree,r.Gen);must(e);must(w.Mkdir("/pages",0755))
 old:=m.Layouts[0]
 for i:=range old.PageSHA{write(w,pname(i),data[old.Name][i*page:(i+1)*page])}
 write(w,"/centroid",dir[old.Name]);r,e=w.Commit();must(e);must(w.Close());check(s,r,old,false)
 var basewire bytes.Buffer;b0,e:=s.FileTreeBundleExport(r.Tree,r.Gen,0,&basewire);must(e)
 t.Logf("base_gen=%d native_wire=%d chunk_bytes=%d chunks=%d",r.Gen,basewire.Len(),b0.ChunkBytes,b0.Chunks)
 must(s.Close())
 for _,l:=range m.Layouts[1:]{
  rootdir:=t.TempDir();s,e:=OpenStore(rootdir);must(e)
  got,e:=s.FileTreeBundleImport(bytes.NewReader(basewire.Bytes()),false);must(e);if got.Root.commit!=r.commit{t.Fatal("base identity")}
  before:=s.allocatedBytes()
  w,e:=s.FileTreeOpen(r.Tree,r.Gen);must(e);start:=time.Now();writes:=0
  for i,p:=range l.PageSHA{if i<len(old.PageSHA)&&p==old.PageSHA[i]{continue};write(w,pname(i),data[l.Name][i*page:(i+1)*page]);writes++}
  write(w,"/centroid",dir[l.Name]);check(s,r,old,false)
  next,e:=w.Commit();must(e);must(w.Close());if next.Gen!=r.Gen+1{t.Fatal("one atomic tree generation")}
  t.Logf("layout=%s changed_pages=%d wall=%s allocated_before=%d allocated_after=%d",l.Name,writes,time.Since(start),before,s.allocatedBytes())
  check(s,r,old,false);check(s,next,l,false)
  var delta,full bytes.Buffer;d,e:=s.FileTreeBundleExport(r.Tree,next.Gen,r.Gen,&delta);must(e);f,e:=s.FileTreeBundleExport(r.Tree,next.Gen,0,&full);must(e)
  t.Logf("layout=%s incremental_wire=%d full_wire=%d inc_chunks=%d inc_chunk_bytes=%d full_chunks=%d full_chunk_bytes=%d",l.Name,delta.Len(),full.Len(),d.Chunks,d.ChunkBytes,f.Chunks,f.ChunkBytes)
  v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)};must(s.Close())
  recipient:=t.TempDir();rec,e:=OpenStore(recipient);must(e)
  _,e=rec.FileTreeBundleImport(bytes.NewReader(basewire.Bytes()),false);must(e);must(rec.Close())
  rec,e=OpenStore(recipient);must(e);rr,e:=rec.FileTreeBundleImport(bytes.NewReader(delta.Bytes()),false);must(e);if rr.Root.commit!=next.commit{t.Fatal("exact imported root")}
  must(rec.Close());rec,e=OpenStore(recipient);must(e);check(rec,r,old,false);check(rec,next,l,true)
  v,e=rec.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)};must(rec.Close())
 }
}
