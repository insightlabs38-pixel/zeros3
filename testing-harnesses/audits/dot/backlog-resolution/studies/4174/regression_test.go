package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"io";"math/rand";"os";"path/filepath";"sort";"syscall";"testing";"time")
func TestBacklogNativeCompositeCompact4174(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type span struct{Offset,Size int64;SHA string}
 var cohorts []struct{Name string;Files []struct{Name,SHA string;Size int64;Packed,Component []span}}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4173/out/partition.json");must(e);must(json.Unmarshal(p,&cohorts));if len(cohorts)!=10{t.Fatal("actual cohorts")}
 alloc:=func(dir string)int64{var n int64;must(filepath.Walk(dir,func(_ string,f os.FileInfo,e error)error{if e!=nil{return e};if x,ok:=f.Sys().(*syscall.Stat_t);ok{n+=x.Blocks*512};return nil}));return n}
 for _,cohort:=range cohorts{t.Run(cohort.Name,func(t *testing.T){
  data:=map[string][]byte{};for _,f:=range cohort.Files{p,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4173_INPUT"),f.Name));must(e);if int64(len(p))!=f.Size||fmt.Sprintf("%x",sha256.Sum256(p))!=f.SHA{t.Fatal("source",f.Name)};data[f.Name]=p}
  for _,mode:=range []string{"component","compact-component","component-group","compact-component-group"}{
   dir:=t.TempDir();s,e:=OpenStore(dir);must(e);w,e:=s.fileTreeNew();must(e);start:=time.Now()
   put:=func(path string,b []byte){op:=FileTreeOp{Op:"put",Path:path,Data:b};must(w.Apply(&op))}
   type member struct{Path string;Off,Size int64;GroupSize int64;GroupSHA [32]byte}
   members:=map[[32]byte]member{};unique:=map[[32]byte][]byte{};manifests:=map[string][32]byte{};manifestBytes:=0;occ:=0
   split:=mode!="raw";component:=true;group:=mode=="component-group"||mode=="compact-component-group";compact:=mode=="compact-component"||mode=="compact-component-group"
   list:=func(f int)[]span{if component{return cohort.Files[f].Component};return cohort.Files[f].Packed}
   if split{
    for i,f:=range cohort.Files{var off int64;for _,q:=range list(i){if q.Offset!=off||q.Size<=0||q.Size>f.Size-off{t.Fatal("partition",f.Name)};b:=data[f.Name][off:off+q.Size];h:=sha256.Sum256(b);if fmt.Sprintf("%x",h)!=q.SHA{t.Fatal("span sha")};if v,ok:=unique[h];ok&&!bytes.Equal(v,b){t.Fatal("identity")};unique[h]=b;off+=q.Size;occ++};if off!=f.Size{t.Fatal("extent")}}
    keys:=make([][32]byte,0,len(unique));for h:=range unique{keys=append(keys,h)};sort.Slice(keys,func(i,j int)bool{return bytes.Compare(keys[i][:],keys[j][:])<0})
    var buf []byte;var batch [][32]byte
    flush:=func(){if len(buf)==0{return};h:=sha256.Sum256(buf);path:=fmt.Sprintf("/group-%x",h);put(path,buf);for _,k:=range batch{m:=members[k];m.Path=path;m.GroupSize=int64(len(buf));m.GroupSHA=h;members[k]=m};buf=nil;batch=nil}
    for _,h:=range keys{b:=unique[h];if !group||len(b)>65536{path:=fmt.Sprintf("/part-%x",h);put(path,b);members[h]=member{Path:path,Size:int64(len(b)),GroupSize:int64(len(b)),GroupSHA:h};continue};if len(buf)+len(b)>65536{flush()};members[h]=member{Off:int64(len(buf)),Size:int64(len(b))};buf=append(buf,b...);batch=append(batch,h)};flush()
   }
   for i,f:=range cohort.Files{if !split{put(fmt.Sprintf("/raw-%d",i),data[f.Name]);continue}
    cm:=CompositeByteManifest{Version:1};idx:=map[string]int{}
    for _,q:=range list(i){b:=data[f.Name][q.Offset:q.Offset+q.Size];h:=sha256.Sum256(b);m:=members[h];j,ok:=idx[m.Path];if !ok{j=len(cm.Sources);idx[m.Path]=j;cm.Sources=append(cm.Sources,CompositeByteSource{Kind:"raw",Path:m.Path,Size:m.GroupSize,SHA:m.GroupSHA})};cm.Spans=append(cm.Spans,CompositeByteSpan{Source:j,Offset:m.Off,Length:m.Size})}
    var wire []byte;var e error;if compact{wire,e=EncodeCompositeByteManifest(cm)}else{wire,e=json.Marshal(cm)};must(e);manifestBytes+=len(wire);manifests[f.Name]=sha256.Sum256(wire);put(fmt.Sprintf("/manifest-%d",i),wire)
   }
   root,e:=w.Commit();must(e);must(w.Close());s.sealSegments();must(s.Close());physical:=alloc(dir);writeNS:=time.Since(start).Nanoseconds()
   s,e=OpenStore(dir);must(e);start=time.Now();rng:=rand.New(rand.NewSource(4173));queries:=0
   for i,f:=range cohort.Files{var rd io.ReaderAt;var c io.Closer;src:=data[f.Name];h:=sha256.Sum256(src)
    if split{v,e:=s.FileTreeOpenCompositeBytes(ctx,root.Tree,root.Gen,fmt.Sprintf("/manifest-%d",i),root.Commitment(),manifests[f.Name],h,f.Size,CompositeByteLimits{OutputBytes:16<<20,ManifestBytes:8<<20,TotalSourceBytes:32<<20,Sources:10000,Spans:10000});must(e);rd=v;c=v}else{v,e:=s.FileTreeOpenReader(root.Tree,root.Gen);must(e);q,e:=v.Open(fmt.Sprintf("/raw-%d",i));must(e);rd=q;c=v}
    hh:=sha256.New();n,e:=io.Copy(hh,io.NewSectionReader(rd,0,f.Size));must(e);if n!=f.Size||!bytes.Equal(hh.Sum(nil),h[:]){t.Fatal("original bytes",f.Name)}
    for j:=0;j<32;j++{off:=rng.Int63n(f.Size);if j<len(f.Component){off=max(int64(0),f.Component[j].Offset-3)};length:=min(int64(4096),f.Size-off);p:=make([]byte,length);n,e:=rd.ReadAt(p,off);if n!=len(p)||e!=nil||!bytes.Equal(p,src[off:off+length]){t.Fatal("range",f.Name,mode,j)};queries++};must(c.Close())
   }
   readNS:=time.Since(start).Nanoseconds();v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)};must(s.Close())
   t.Logf("actual mode=%s sources=%d unique=%d occurrences=%d manifests=%d allocated=%d writeNS=%d fullAndSelectedNS=%d selected=%d",mode,len(cohort.Files),len(unique),occ,manifestBytes,physical,writeNS,readNS,queries)
  }
 })}
}
