package main
import("bytes";"compress/zlib";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"io";"math";"os";"path/filepath";"slices";"testing";"time")
type sparsePage2392 struct{SHA string;Bytes int}
type sparseQuery2392 struct{R0,R1,C0,C1,Rows int;SHA string}
type sparseVer2392 struct{Version,Numeric,Zeros int;SemanticSHA string;Layouts map[string][]sparsePage2392;Queries []sparseQuery2392}
type sparseFixture2392 struct{CoordinatesSHA string;Slots,Rows,Cols int;Versions []sparseVer2392}
func TestBacklogNativeSparseRouted2392(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};sha:=func(p []byte)string{return fmt.Sprintf("%x",sha256.Sum256(p))}
 fdir:="/workspace/scratch/59970b1bf780/zs-sparse2358/tree-fixtures";read:=func(n string)[]byte{p,e:=os.ReadFile(filepath.Join(fdir,n));must(e);return p}
 mr:=read("manifest.json");if sha(mr)!="572f05f08ca609dad94dd258dbbbf69f557309df5df32b7716ff0250d946593f"{t.Fatal("fixture identity")}
 var mf sparseFixture2392;must(json.Unmarshal(mr,&mf));if len(mf.Versions)!=44||mf.Slots!=20800{t.Fatal("fixture geometry")}
 const cap=1024
 route:=func(slots []uint64)[]byte{
  count:=(len(slots)+cap-1)/cap; width:=(count+7)/8
  mask:=make([]byte,(mf.Rows+mf.Cols)*width)
  for i,k:=range slots{page:=i/cap;r,c:=int(k)/mf.Cols,int(k)%mf.Cols;mask[r*width+page/8]|=1<<uint(page%8);mask[(mf.Rows+c)*width+page/8]|=1<<uint(page%8)}
  var z bytes.Buffer;zw,e:=zlib.NewWriterLevel(&z,6);must(e);_,e=zw.Write(mask);must(e);must(zw.Close());return z.Bytes()
 }
 decodeRoute:=func(z []byte,n int)[]byte{r,e:=zlib.NewReader(bytes.NewReader(z));must(e);p,e:=io.ReadAll(r);must(e);must(r.Close());if len(p)!=(mf.Rows+mf.Cols)*((n+7)/8){t.Fatal("routing geometry")};return p}
 type row struct{k uint64;s byte;v uint64}
 type meta struct{Version,Slots int;SemanticSHA string;Coords,Pages []sparsePage2392;Route sparsePage2392}
 enc:=func(rs []row)[]byte{var out []byte;for _,r:=range rs{out=binary.LittleEndian.AppendUint64(out,r.k);out=append(out,r.s);out=binary.LittleEndian.AppendUint64(out,r.v)};return out}
 get:=func(rd *FileTreeReader,name string,p sparsePage2392)[]byte{f,e:=rd.Open(name);must(e);b:=make([]byte,p.Bytes);n,e:=f.ReadAt(b,0);if e!=nil&&e!=io.EOF{must(e)};if n!=len(b)||sha(b)!=p.SHA{t.Fatal("exact native page")};n,e=f.ReadAt(make([]byte,1),int64(len(b)));if n!=0||e!=io.EOF{t.Fatal("exact native length")};return b}
 write:=func(w *FileTree,n string,b []byte){f,e:=w.OpenFile(n,os.O_CREATE|os.O_TRUNC|os.O_WRONLY,0644);must(e);nbytes,e:=f.WriteAt(b,0);must(e);if nbytes!=len(b){t.Fatal("short write")};must(f.Close())}
 path:=func(kind string,i int)string{return fmt.Sprintf("/%s/%04d",kind,i)}
 selectRows:=func(rs []row,q sparseQuery2392)[]row{var out []row;for _,x:=range rs{r,c:=int(x.k)/mf.Cols,int(x.k)%mf.Cols;if r>=q.R0&&r<q.R1&&c>=q.C0&&c<q.C1{out=append(out,x)}};return out}
 check:=func(s *Store,r *FileTreeRoot,m meta,v sparseVer2392,queries bool)(int64,int64){
  rd,e:=s.FileTreeOpenReader(r.Tree,r.Gen);must(e);defer rd.Close();must(rd.Check());raw,e:=json.Marshal(m);must(e);get(rd,"/meta.json",sparsePage2392{sha(raw),len(raw)})
  var universe []uint64;var dirbytes int64;known:=map[uint64]bool{}
  for i,p:=range m.Coords{b:=get(rd,path("coordinates",i),p);dirbytes+=int64(len(b));if len(b)%8!=0||len(b)>cap*8{t.Fatal("coordinate page")};for j:=0;j<len(b);j+=8{k:=binary.LittleEndian.Uint64(b[j:]);if known[k]||k>=uint64(mf.Rows*mf.Cols){t.Fatal("unique coordinate")};known[k]=true;universe=append(universe,k)}}
  if len(universe)!=m.Slots{t.Fatal("directory coverage")}
  rb:=get(rd,"/route.bin",m.Route);if !bytes.Equal(rb,route(universe)){t.Fatal("complete native routing relation")};_ = decodeRoute(rb,len(m.Pages))
  decode:=func(i int)[]row{p:=get(rd,path("pages",i),m.Pages[i]);st:=i*cap;n:=min(cap,len(universe)-st);off:=(n+3)/4;if n<=0||off>len(p){t.Fatal("page shape")};var rs []row
   for j:=range n{x:=(p[j/4]>>uint(2*(j%4)))&3;if x==0{continue};var val uint64;if x==2{if off+8>len(p){t.Fatal("value length")};val=binary.LittleEndian.Uint64(p[off:]);off+=8;if math.Float64frombits(val)==0{t.Fatal("numeric zero")}}else if x!=1{t.Fatal("unknown state")};rs=append(rs,row{universe[st+j],x,val})};if off!=len(p){t.Fatal("page termination")};return rs}
  sortrows:=func(rs []row){slices.SortFunc(rs,func(a,b row)int{if a.k<b.k{return -1};if a.k>b.k{return 1};return 0})}
  var full []row;for i:=range m.Pages{full=append(full,decode(i)...)};sortrows(full);if len(full)!=v.Numeric+v.Zeros||sha(enc(full))!=v.SemanticSHA{t.Fatal("exact source proof",v.Version)}
  var selected int64
  if queries{
   dirbytes=0
   // Separate selected reader with only the trusted routing sidecar and selected page reads.
   qrd,e:=s.FileTreeOpenReader(r.Tree,r.Gen);must(e);defer qrd.Close()
   for _,q:=range v.Queries{ind:=selectRows(full,q);if len(ind)!=q.Rows||sha(enc(ind))!=q.SHA{t.Fatal("source selection")}
    routed:=get(qrd,"/route.bin",m.Route);dirbytes+=int64(len(routed));weights:=decodeRoute(routed,len(m.Pages));width:=(len(m.Pages)+7)/8;a,b:=make([]byte,width),make([]byte,width)
    for j:=q.R0;j<q.R1;j++{for k:=range width{a[k]|=weights[j*width+k]}}
    for j:=q.C0;j<q.C1;j++{for k:=range width{b[k]|=weights[(mf.Rows+j)*width+k]}}
    var got []row
    for i:=range m.Pages{if a[i/8]&b[i/8]&(1<<uint(i%8))==0{continue}
     coord:=get(qrd,path("coordinates",i),m.Coords[i]);dirbytes+=int64(len(coord));p:=get(qrd,path("pages",i),m.Pages[i]);selected+=int64(len(p))
     n:=len(coord)/8;off:=(n+3)/4;if len(coord)%8!=0||off>len(p){t.Fatal("selected shape")}
     var rs []row;for j:=range n{x:=(p[j/4]>>uint(2*(j%4)))&3;if x==0{continue};var val uint64;if x==2{if off+8>len(p){t.Fatal("selected numeric length")};val=binary.LittleEndian.Uint64(p[off:]);off+=8}else if x!=1{t.Fatal("selected state")};rs=append(rs,row{binary.LittleEndian.Uint64(coord[j*8:]),x,val})};if off!=len(p){t.Fatal("selected tail")};got=append(got,selectRows(rs,q)...)
    };sortrows(got);if !bytes.Equal(enc(got),enc(ind)){t.Fatal("exact routed native selection")}
   }
  }
  return dirbytes,selected
 }
 dir,recdir:=t.TempDir(),t.TempDir();s,e:=OpenStore(dir);must(e);rec,e:=OpenStore(recdir);must(e);root,e:=s.FileTreeCreate();must(e)
 var slots []uint64;known:=map[uint64]int{};var prior meta;var first *FileTreeRoot;var firstmeta meta;var totalWire,initial,selected,dirread int64;var coordChanges,dataChanges int
 start:=time.Now()
 for _,v:=range mf.Versions{
  // Only this version's actual independent source pages are consumed here; no union fixture read.
  active:=map[uint64]row{};var canonical []byte
  for i,p:=range v.Layouts["independent"]{b:=read(filepath.Join("independent",fmt.Sprint(v.Version),fmt.Sprintf("%04d.bin",i)));if len(b)!=p.Bytes||sha(b)!=p.SHA||len(b)%17!=0{t.Fatal("source identity")};canonical=append(canonical,b...)
   for j:=0;j<len(b);j+=17{k:=binary.LittleEndian.Uint64(b[j:]);r:=row{k,b[j+8],binary.LittleEndian.Uint64(b[j+9:])};if _,ok:=active[k];ok{t.Fatal("duplicate source coordinate")};active[k]=r;if _,ok:=known[k];!ok{known[k]=len(slots);slots=append(slots,k)}}
  }
  if sha(canonical)!=v.SemanticSHA{t.Fatal("complete source")}
  if v.Version==1&&len(slots)!=11404{t.Fatal("first actual enrollment")}
  w,e:=s.FileTreeOpen(root.Tree,root.Gen);must(e);if v.Version==1{must(w.Mkdir("/coordinates",0755));must(w.Mkdir("/pages",0755))}
  m:=meta{Version:v.Version,Slots:len(slots),SemanticSHA:v.SemanticSHA}
  for j:=0;j<len(slots);j+=cap{group:=slots[j:min(j+cap,len(slots))];var coord,values []byte;states:=make([]byte,(len(group)+3)/4)
   for i,k:=range group{coord=binary.LittleEndian.AppendUint64(coord,k);r,ok:=active[k];if !ok{continue};states[i/4]|=r.s<<uint(2*(i%4));if r.s==2{values=binary.LittleEndian.AppendUint64(values,r.v)}}
   payload:=append(states,values...);ix:=j/cap;c,p:=sparsePage2392{sha(coord),len(coord)},sparsePage2392{sha(payload),len(payload)};m.Coords=append(m.Coords,c);m.Pages=append(m.Pages,p)
   if ix>=len(prior.Coords)||prior.Coords[ix]!=c{write(w,path("coordinates",ix),coord);coordChanges++}
   if ix>=len(prior.Pages)||prior.Pages[ix]!=p{write(w,path("pages",ix),payload);dataChanges++}
  }
  rb:=route(slots);m.Route=sparsePage2392{SHA:sha(rb),Bytes:len(rb)};if prior.Route!=m.Route{write(w,"/route.bin",rb)}
  mb,e:=json.Marshal(m);must(e);write(w,"/meta.json",mb);next,e:=w.Commit();must(e);must(w.Close());if next.Gen!=root.Gen+1{t.Fatal("atomic generation")}
  check(s,next,m,v,false)
  from:=root.Gen;if v.Version==1{from=0;first=next;firstmeta=m}
  var wire bytes.Buffer;ex,e:=s.FileTreeBundleExport(root.Tree,next.Gen,from,&wire);must(e);if ex.BundleBytes!=int64(wire.Len()){t.Fatal("bundle accounting")};imp,e:=rec.FileTreeBundleImport(bytes.NewReader(wire.Bytes()),false);must(e);if imp.Root.commit!=next.commit{t.Fatal("exact native root")}
  db,pb:=check(rec,imp.Root,m,v,true);dirread+=db;selected+=pb
  if v.Version==1{initial=int64(wire.Len())}else{totalWire+=int64(wire.Len())}
  t.Logf("version=%d slots=%d pages=%d wire=%d allocated=%d",v.Version,len(slots),len(m.Pages),wire.Len(),s.allocatedBytes());prior=m;root=next
 }
 if len(slots)!=mf.Slots{t.Fatal("final actual enrollment")}
 gens,e:=s.FileTreeGenerations(root.Tree);must(e);if len(gens)<44{t.Fatal("retained history")}
 s.sealSegments();must(s.Close());_,e=gcCollect(dir,true);must(e)
 rep,e:=repackStore(dir,repackOptions{TargetBytes:4<<20,MaxLivePercent:100,Compress:true,KeepUnchanged:false,Layout:layoutLocality});must(e);if !rep.LiveSetOK{t.Fatal(rep.Issues)}
 s,e=OpenStore(dir);must(e);var packBytes,logical,stored int64;for _,p:=range s.packSnap().packs{packBytes+=p.size;logical+=p.logical;stored+=p.stored}
 check(s,first,firstmeta,mf.Versions[0],false);check(s,root,prior,mf.Versions[43],false);v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)};must(rec.Close());rec,e=OpenStore(recdir);must(e);check(rec,first,firstmeta,mf.Versions[0],false);check(rec,root,prior,mf.Versions[43],false);v,e=rec.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
 t.Logf("causal coord_changes=%d data_changes=%d initial_wire=%d incremental_wire=%d selected_dir_bytes=%d selected_payload_bytes=%d allocated=%d pack_bytes=%d logical=%d stored=%d wall=%s",coordChanges,dataChanges,initial,totalWire,dirread,selected,s.allocatedBytes(),packBytes,logical,stored,time.Since(start));must(s.Close());must(rec.Close())
}
