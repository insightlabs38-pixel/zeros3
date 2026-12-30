package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"math/rand";"os";"path/filepath";"sort";"sync";"testing";"time")
func TestBacklogNativeCompositeFamily4175(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type span struct{Offset,Size int64;SHA string}
 var cohorts []struct{Name string;Files []struct{Name,SHA string;Size int64;Component []span}}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4173/out/partition.json");must(e);must(json.Unmarshal(p,&cohorts));if len(cohorts)!=10{t.Fatal("actual cohorts")}
 for _,cohort:=range cohorts{t.Run(cohort.Name,func(t *testing.T){
  data:=map[string][]byte{};unique:=map[[32]byte][]byte{}
  for _,f:=range cohort.Files{p,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4173_INPUT"),f.Name));must(e);if int64(len(p))!=f.Size||fmt.Sprintf("%x",sha256.Sum256(p))!=f.SHA{t.Fatal("source",f.Name)};data[f.Name]=p
   var off int64;for _,q:=range f.Component{if q.Offset!=off||q.Size<=0||q.Size>f.Size-off{t.Fatal("partition")};b:=p[off:off+q.Size];h:=sha256.Sum256(b);if fmt.Sprintf("%x",h)!=q.SHA{t.Fatal("span identity")};unique[h]=b;off+=q.Size};if off!=f.Size{t.Fatal("partition extent")}
  }
  s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
  put:=func(path string,b []byte){op:=FileTreeOp{Op:"put",Path:path,Data:b};must(w.Apply(&op))}
  type member struct{Source CompositeByteSource;Off int64}
  members:=map[[32]byte]member{};keys:=make([][32]byte,0,len(unique));for h:=range unique{keys=append(keys,h)};sort.Slice(keys,func(i,j int)bool{return bytes.Compare(keys[i][:],keys[j][:])<0})
  var buf []byte;var batch [][32]byte;var rawBytes int64;var groups int;first:=""
  flush:=func(){if len(buf)==0{return};h:=sha256.Sum256(buf);path:=fmt.Sprintf("/group-%x",h);put(path,buf);if first==""{first=path};rawBytes+=int64(len(buf));groups++;for _,k:=range batch{q:=members[k];q.Source=CompositeByteSource{Kind:"raw",Path:path,Size:int64(len(buf)),SHA:h};members[k]=q};buf=nil;batch=nil}
  for _,h:=range keys{b:=unique[h];if len(b)>65536{path:=fmt.Sprintf("/part-%x",h);put(path,b);members[h]=member{Source:CompositeByteSource{Kind:"raw",Path:path,Size:int64(len(b)),SHA:h}};if first==""{first=path};rawBytes+=int64(len(b));groups++;continue};if len(buf)+len(b)>65536{flush()};members[h]=member{Off:int64(len(buf))};buf=append(buf,b...);batch=append(batch,h)};flush()
  lim:=CompositeByteLimits{OutputBytes:16<<20,ManifestBytes:8<<20,TotalSourceBytes:32<<20,Sources:10000,Spans:10000}
  var requests []CompositeByteFamilyRequest;var output,independentBytes int64;refs:=0
  for i,f:=range cohort.Files{m:=CompositeByteManifest{Version:1};idx:=map[string]int{}
   for _,q:=range f.Component{h:=sha256.Sum256(data[f.Name][q.Offset:q.Offset+q.Size]);v:=members[h];j,ok:=idx[v.Source.Path];if !ok{j=len(m.Sources);idx[v.Source.Path]=j;m.Sources=append(m.Sources,v.Source);refs++;independentBytes+=v.Source.Size};m.Spans=append(m.Spans,CompositeByteSpan{Source:j,Offset:v.Off,Length:q.Size})}
   b,e:=json.Marshal(m);must(e);path:=fmt.Sprintf("/layout-%d",i);put(path,b);requests=append(requests,CompositeByteFamilyRequest{path,sha256.Sum256(b),sha256.Sum256(data[f.Name]),f.Size,lim});output+=f.Size
  }
  root,e:=w.Commit();must(e);must(w.Close());bl:=CompositeByteFamilyLimits{Outputs:len(requests),SourceReferences:refs,OutputBytes:output,RawVerifiedBytes:rawBytes}
  start:=time.Now();for _,q:=range requests{v,e:=s.FileTreeOpenCompositeBytes(ctx,root.Tree,root.Gen,q.Path,root.Commitment(),q.ManifestSHA,q.OutputSHA,q.OutputSize,q.Limits);must(e);must(v.Close())};singleNS:=time.Since(start).Nanoseconds()
  start=time.Now();f,e:=s.FileTreeOpenCompositeByteFamily(ctx,root.Tree,root.Gen,root.Commitment(),requests,bl);must(e);familyNS:=time.Since(start).Nanoseconds();defer f.Close()
  stats:=f.Stats();if stats.RawProofs!=groups||stats.RawProofHits!=refs-groups||stats.RawProofBytes!=rawBytes||stats.SourceReferences!=refs||f.Len()!=len(requests){t.Fatal("proof accounting",stats,groups,refs,rawBytes)}
  for i,q:=range requests{size,e:=f.Size(i);must(e);if size!=q.OutputSize{t.Fatal("size")};b:=make([]byte,size);n,e:=f.ReadAt(i,b,0);must(e);if n!=len(b)||!bytes.Equal(b,data[cohort.Files[i].Name]){t.Fatal("full")}}
  // New generation changes a referenced source. The already-proven old
  // root remains exact, and family cannot transfer that proof to new root.
  w2,e:=s.FileTreeOpen(root.Tree,root.Gen);must(e);op:=FileTreeOp{Op:"put",Path:first,Data:[]byte("new generation")};must(w2.Apply(&op));next,e:=w2.Commit();must(e);must(w2.Close())
  if bad,e:=s.FileTreeOpenCompositeByteFamily(ctx,next.Tree,next.Gen,next.Commitment(),requests,bl);e==nil{bad.Close();t.Fatal("new generation proof reuse")}
  var wg sync.WaitGroup;fail:=make(chan string,8)
  for z:=0;z<8;z++{wg.Add(1);go func(z int){defer wg.Done();r:=rand.New(rand.NewSource(int64(4175+z)));for j:=0;j<32;j++{i:=r.Intn(len(requests));b:=data[cohort.Files[i].Name];off:=r.Intn(len(b));p:=make([]byte,min(4096,len(b)-off));n,e:=f.ReadAt(i,p,int64(off));if n!=len(p)||e!=nil||!bytes.Equal(p,b[off:off+len(p)]){fail<-fmt.Sprintf("%d/%d",z,j);return}}}(z)};wg.Wait();close(fail);for x:=range fail{t.Fatal(x)}
  refuse:=func(req []CompositeByteFamilyRequest,l CompositeByteFamilyLimits){t.Helper();if z,e:=s.FileTreeOpenCompositeByteFamily(ctx,root.Tree,root.Gen,root.Commitment(),req,l);e==nil{z.Close();t.Fatal("accepted invalid family")}}
  bad:=append([]CompositeByteFamilyRequest(nil),requests...);bad[len(bad)-1].OutputSHA=[32]byte{1};refuse(bad,bl)
  l:=bl;l.RawVerifiedBytes--;refuse(requests,l);l=bl;l.SourceReferences--;refuse(requests,l);l=bl;l.OutputBytes--;refuse(requests,l)
  must(f.Close());if _,e:=f.ReadAt(0,make([]byte,1),0);e==nil{t.Fatal("closed")}
  t.Logf("actual files=%d individualRawProofBytes=%d familyRawProofBytes=%d refs=%d distinct=%d shared=%d singleOpenNS=%d familyOpenNS=%d selected=256",len(requests),independentBytes,rawBytes,refs,groups,refs-groups,singleNS,familyNS)
 })}
}
