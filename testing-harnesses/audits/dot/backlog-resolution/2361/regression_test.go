package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "io"
 "math"
 "os"
 "path/filepath"
 "testing"
 "time"
)
type sparsePage2361 struct{SHA string;Bytes int}
type sparseQuery2361 struct{R0,R1,C0,C1,Rows int;SHA string}
type sparseVer2361 struct{Version,Numeric,Zeros int;SemanticSHA string;Layouts map[string][]sparsePage2361;Queries []sparseQuery2361}
type sparseFixture2361 struct{CoordinatesSHA string;Slots,Rows,Cols int;Versions []sparseVer2361}
func TestBacklogNativeSparseSequence2361(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 sha:=func(p []byte)string{return fmt.Sprintf("%x",sha256.Sum256(p))}
 fdir:="/workspace/scratch/59970b1bf780/zs-sparse2358/tree-fixtures"
 read:=func(n string)[]byte{p,e:=os.ReadFile(filepath.Join(fdir,n));must(e);return p}
 mr:=read("manifest.json");if sha(mr)!="572f05f08ca609dad94dd258dbbbf69f557309df5df32b7716ff0250d946593f"{t.Fatal("fixture identity")}
 var m sparseFixture2361;must(json.Unmarshal(mr,&m));coords:=read("coords.bin")
 if m.Slots!=20800||m.Rows!=2836||m.Cols!=2836||len(m.Versions)!=44||len(coords)!=m.Slots*8||sha(coords)!=m.CoordinatesSHA{t.Fatal("official union identity")}
 var universe []uint64;for i:=0;i<len(coords);i+=8{u:=binary.LittleEndian.Uint64(coords[i:]);if u>=uint64(m.Rows*m.Cols)||len(universe)>0&&u<=universe[len(universe)-1]{t.Fatal("union order")};universe=append(universe,u)}
 const cap=1024
 pname:=func(i int)string{return fmt.Sprintf("/pages/%04d",i)}
 get:=func(rd *FileTreeReader,name string,n int)[]byte{f,e:=rd.Open(name);must(e);p:=make([]byte,n);g,e:=f.ReadAt(p,0);if e!=nil&&e!=io.EOF{must(e)};if g!=len(p){t.Fatal("short file")};g,e=f.ReadAt(make([]byte,1),int64(n));if g!=0||e!=io.EOF{t.Fatal("wrong file geometry")};return p}
 write:=func(w *FileTree,n string,p []byte){f,e:=w.OpenFile(n,os.O_CREATE|os.O_TRUNC|os.O_WRONLY,0644);must(e);got,e:=f.WriteAt(p,0);must(e);if got!=len(p){t.Fatal("short write")};must(f.Close())}
 // Stable-page decoder restores exact original tuple bytes (including structural zero state).
 decode:=func(index int,p []byte)[]byte{
  at:=index*cap;n:=min(cap,len(universe)-at);stateBytes:=(n+3)/4;off:=stateBytes
  if n<=0||len(p)<stateBytes{t.Fatal("stable geometry")}
  var out []byte
  for j:=0;j<n;j++{x:=(p[j/4]>>uint(2*(j%4)))&3;if x==0{continue};var v uint64
   if x==2{if off+8>len(p){t.Fatal("numeric length")};v=binary.LittleEndian.Uint64(p[off:]);off+=8;if math.Float64frombits(v)==0{t.Fatal("explicit state")}}else if x!=1{t.Fatal("invalid state")}
   out=binary.LittleEndian.AppendUint64(out,universe[at+j]);out=append(out,x);out=binary.LittleEndian.AppendUint64(out,v)
  }
  if off!=len(p){t.Fatal("stable termination")};return out
 }
 checkRows:=func(p []byte,v sparseVer2361){if len(p)!=(v.Numeric+v.Zeros)*17||sha(p)!=v.SemanticSHA{t.Fatal("canonical complete semantic proof",v.Version)};var prev uint64;var zero,numeric int
  for i:=0;i<len(p);i+=17{k:=binary.LittleEndian.Uint64(p[i:]);x:=p[i+8];val:=binary.LittleEndian.Uint64(p[i+9:]);if i>0&&k<=prev{t.Fatal("canonical order")};prev=k;if x==1&&val==0{zero++}else if x==2&&math.Float64frombits(val)!=0{numeric++}else{t.Fatal("coordinate state")}}
  if zero!=v.Zeros||numeric!=v.Numeric{t.Fatal("explicit structural zero distinction")}
 }
 selectRows:=func(p []byte,q sparseQuery2361)[]byte{var out []byte;for i:=0;i<len(p);i+=17{k:=binary.LittleEndian.Uint64(p[i:]);r,c:=int(k)/m.Cols,int(k)%m.Cols;if r>=q.R0&&r<q.R1&&c>=q.C0&&c<q.C1{out=append(out,p[i:i+17]...)}};return out}
 meta:=func(name string,v sparseVer2361)[]byte{p,e:=json.Marshal(struct{Version int;SemanticSHA string;Pages []sparsePage2361}{v.Version,v.SemanticSHA,v.Layouts[name]});must(e);return p}
 checkRoot:=func(s *Store,r *FileTreeRoot,name string,v sparseVer2361,query bool)int64{
  rd,e:=s.FileTreeOpenReader(r.Tree,r.Gen);must(e);defer rd.Close();must(rd.Check())
  info:=meta(name,v);if !bytes.Equal(get(rd,"/meta.json",len(info)),info){t.Fatal("atomic version metadata")}
  if name=="stable"&&!bytes.Equal(get(rd,"/coordinates.bin",len(coords)),coords){t.Fatal("shared coordinate directory")}
  ps:=v.Layouts[name];var full []byte
  for i,p:=range ps{b:=get(rd,pname(i),p.Bytes);if sha(b)!=p.SHA{t.Fatal("exact page identity")};if name=="stable"{b=decode(i,b)};full=append(full,b...)}
  checkRows(full,v);var selectedBytes int64
  if query{for _,q:=range v.Queries{
   independent:=selectRows(full,q);if len(independent)!=q.Rows*17||sha(independent)!=q.SHA{t.Fatal("independent exact query")}
   if name!="stable"{continue}
   wanted:=map[int]bool{};for i,k:=range universe{rr,cc:=int(k)/m.Cols,int(k)%m.Cols;if rr>=q.R0&&rr<q.R1&&cc>=q.C0&&cc<q.C1{wanted[i/cap]=true}}
   var got []byte;for i,p:=range ps{if !wanted[i]{continue};b:=get(rd,pname(i),p.Bytes);selectedBytes+=int64(len(b));if sha(b)!=p.SHA{t.Fatal("selected page")};got=append(got,selectRows(decode(i,b),q)...)}
   if !bytes.Equal(got,independent){t.Fatal("selected native sparse view")}
  }}
  return selectedBytes
 }
 for _,name:=range []string{"independent","stable"}{
  dir:=t.TempDir();s,e:=OpenStore(dir);must(e);recdir:=t.TempDir();rec,e:=OpenStore(recdir);must(e)
  root,e:=s.FileTreeCreate();must(e);var prior []sparsePage2361;var first *FileTreeRoot
  var totalWire,fullFirst,selectedBytes int64;var totalChanges int
  start:=time.Now()
  for _,v:=range m.Versions{
   w,e:=s.FileTreeOpen(root.Tree,root.Gen);must(e)
   if v.Version==1{must(w.Mkdir("/pages",0755));if name=="stable"{write(w,"/coordinates.bin",coords)}}
   ps:=v.Layouts[name];changed:=0
   for i,p:=range ps{if i<len(prior)&&prior[i]==p{continue};b:=read(filepath.Join(name,fmt.Sprint(v.Version),fmt.Sprintf("%04d.bin",i)));if len(b)!=p.Bytes||sha(b)!=p.SHA{t.Fatal("actual producer page")};write(w,pname(i),b);changed++}
   for i:=len(ps);i<len(prior);i++{must(w.Remove(pname(i)));changed++}
   write(w,"/meta.json",meta(name,v));next,e:=w.Commit();must(e);must(w.Close());if next.Gen!=root.Gen+1{t.Fatal("atomic generation")}
   checkRoot(s,next,name,v,false)
   if v.Version==1{first=next}
   var wire bytes.Buffer;from:=root.Gen;if v.Version==1{from=0}
   ex,e:=s.FileTreeBundleExport(root.Tree,next.Gen,from,&wire);must(e);if ex.BundleBytes!=int64(wire.Len()){t.Fatal("native bundle accounting")}
   imp,e:=rec.FileTreeBundleImport(bytes.NewReader(wire.Bytes()),false);must(e);if imp.Root.commit!=next.commit{t.Fatal("recipient exact root")}
   selectedBytes+=checkRoot(rec,imp.Root,name,v,true)
   if v.Version==1{fullFirst=int64(wire.Len())}else{totalWire+=int64(wire.Len())}
   totalChanges+=changed;t.Logf("layout=%s version=%d pages=%d changed=%d native_wire=%d chunks=%d chunk_bytes=%d allocated=%d",name,v.Version,len(ps),changed,wire.Len(),ex.Chunks,ex.ChunkBytes,s.allocatedBytes())
   root=next;prior=ps
  }
  priorFirst,e:=s.FileTreeRootAt(first.Tree,first.Gen);must(e);if priorFirst.commit!=first.commit{t.Fatal("retained first native root")}
  issued,e:=s.FileTreeGenerations(root.Tree);must(e);if len(issued)<44{t.Fatal("retained sequence",len(issued))}
  s.sealSegments();must(s.Close());_,e=gcCollect(dir,true);must(e)
  rep,e:=repackStore(dir,repackOptions{TargetBytes:4<<20,MaxLivePercent:100,Compress:true,KeepUnchanged:false,Layout:layoutLocality});must(e);if !rep.LiveSetOK{t.Fatal(rep.Issues)}
  s,e=OpenStore(dir);must(e);var packBytes,logical,stored int64;for _,p:=range s.packSnap().packs{packBytes+=p.size;logical+=p.logical;stored+=p.stored}
  checkRoot(s,first,name,m.Versions[0],false);checkRoot(s,root,name,m.Versions[43],false)
  v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)};must(rec.Close())
  rec,e=OpenStore(recdir);must(e);checkRoot(rec,first,name,m.Versions[0],false);checkRoot(rec,root,name,m.Versions[43],false);v,e=rec.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
  t.Logf("layout=%s total_changed=%d initial_wire=%d incremental_wire_total=%d selected_stable_bytes=%d allocated=%d pack_bytes=%d logical=%d stored=%d wall=%s",name,totalChanges,fullFirst,totalWire,selectedBytes,s.allocatedBytes(),packBytes,logical,stored,time.Since(start))
  must(s.Close());must(rec.Close())
 }
}
