package main
import("archive/tar";"bytes";"compress/gzip";"crypto/sha256";"fmt";"io";"os";"path/filepath";"slices";"strings";"syscall";"testing";"time")
func cpu580()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
type arch580file struct{name string;body []byte}
func load580(t *testing.T,version string) []arch580file{
 f,e:=os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_580_TS"),version+".tgz"));if e!=nil{t.Fatal(e)};defer f.Close();g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer g.Close()
 r:=tar.NewReader(g);var files []arch580file;var total int64
 for{h,e:=r.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA{continue};if h.Size<256||h.Size>8<<20||total+h.Size>10<<20{continue};if !strings.HasPrefix(h.Name,"package/"){t.Fatal("corpus path")};b,e:=io.ReadAll(r);if e!=nil||int64(len(b))!=h.Size{t.Fatal("source exact",e)};files=append(files,arch580file{strings.TrimPrefix(h.Name,"package/"),b});total+=h.Size}
 if total<2<<20{t.Fatal("inadequate native block scale",version,total)};slices.SortFunc(files,func(a,b arch580file)int{return strings.Compare(a.name,b.name)});t.Logf("source_version=%s files=%d logical=%d",version,len(files),total);return files
}
// One feature per fixed 128-byte sample, using rolling Gear maximum; deduplicate repeated features inside each chunk.
func features580(b []byte) []uint64 {
 out:=make([]uint64,0,(len(b)+127)/128);var roll,hi uint64
 for i,v:=range b {roll=roll<<1+gearTable[v];hi=max(hi,roll);if (i+1)%128==0{out=append(out,hi);hi=0}}
 if len(b)%128!=0{out=append(out,hi)}
 slices.Sort(out);return slices.Compact(out)
}
type graph580 struct{edges []map[int]int;counts []int;skipped int;links int}
func buildGraph580(records []rec580)graph580 {
 g:=graph580{edges:make([]map[int]int,len(records)),counts:make([]int,len(records))}
 // Cap feature owner count to bound graph construction and de-emphasize common text fragments.
 const fanout=32
 buckets:=map[uint64][]int{}
 for i,r:=range records{g.edges[i]=map[int]int{};fs:=features580(r.raw);g.counts[i]=len(fs);for _,f:=range fs{v:=buckets[f];if len(v)<=fanout{buckets[f]=append(v,i)}}}
 for _,owners:=range buckets{if len(owners)>fanout{g.skipped++;continue};for i:=range owners{for j:=i+1;j<len(owners);j++{x,y:=owners[i],owners[j];g.edges[x][y]++;g.edges[y][x]++}}}
 for i:=range g.edges{for j,c:=range g.edges[i]{g.edges[i][j]=int(int64(c)*2000000/int64(max(1,g.counts[i]+g.counts[j])));g.links++}}
 return g
}
func orderGraph580(records []rec580,g graph580,locality bool,manifests [][][32]byte) []int {
 n:=len(records);edges:=make([]map[int]int,n);for i,m:=range g.edges{edges[i]=make(map[int]int,len(m));for j,v:=range m{edges[i][j]=v}}
 if locality {
  toIndex:=map[[32]byte]int{};for i,r:=range records{toIndex[r.r.sum]=i}
  // Fixed bonus for logical adjacent chunks, counted once per pair across roots.
  type pair struct{x,y int};seen:=map[pair]bool{}
  for _,file:=range manifests{for k:=1;k<len(file);k++{x,y:=toIndex[file[k-1]],toIndex[file[k]];if x==y{continue};if x>y{x,y=y,x};q:=pair{x,y};if !seen[q]{seen[q]=true;edges[x][y]+=200000;edges[y][x]+=200000}}}
 }
 used:=make([]bool,n);score:=make([]int64,n);order:=make([]int,0,n);remain:=archiveBlockBytes
 for len(order)<n{
  best:=-1;var bestScore int64=-1
  for i,r:=range records{if !used[i]&&len(r.raw)<=remain&&(score[i]>bestScore||score[i]==bestScore&&(best<0||i<best)){best,bestScore=i,score[i]}}
  if best<0{remain=archiveBlockBytes;clear(score);continue}
  used[best]=true;order=append(order,best);remain-=len(records[best].raw)
  for k,w:=range edges[best]{if !used[k]{score[k]+=int64(w)}}
 }
 return order
}
type rec580 struct{r archiveRec;raw []byte;}
func TestBacklogArchiveOrder580(t *testing.T){
 for _,mode:=range []string{"stable-path","version-renamed","heldout-renamed"}{t.Run(mode,func(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 var roots []archiveRoot;var manifests [][][32]byte
 versions:=[]string{"3.9.10","4.0.8","4.3.3"};if mode=="heldout-renamed"{versions=[]string{"2.0.9","2.0.10","2.1.4"}}
 for j,v:=range versions{
  files:=load580(t,v);prefix:="";if mode!="stable-path"{prefix=fmt.Sprintf("release%d/",j)}
  for _,x:=range files{done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(x.body),true,ingestOptions{size:int64(len(x.body)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",prefix+x.name,ing,"application/octet-stream",nil,putCondition{})};done();if e!=nil{t.Fatal(e)}}
  entries,e:=s.captureSnapshotEntries("b",strings.TrimSuffix(prefix,"/"));if e!=nil||len(entries)==0{t.Fatal(e)}
  d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b",SourcePrefix:strings.TrimSuffix(prefix,"/"),Entries:entries}
  if e=s.publishSnapshot(d);e!=nil{t.Fatal(e)};roots=append(roots,archiveRoot{Kind:"snapshot",ID:d.SnapshotID})
  for _,x:=range entries{sha,e:=decodeHexSHA256(x.ManifestSHA256);if e!=nil{t.Fatal(e)};_,m,e:=s.readBundleManifest(bundleManifestRef{x.ManifestUUID,sha});if e!=nil{t.Fatal(e)};var sums [][32]byte;for _,r:=range m.Chunks{k,e:=decodeHexSHA256(r.SHA256);if e!=nil{t.Fatal(e)};sums=append(sums,k)};if len(sums)>0{manifests=append(manifests,sums)}}
 }
 // Write the actual current portable archive and run its independent native verifier.
 path:=filepath.Join(t.TempDir(),"baseline.tar");f,e:=os.Create(path);if e!=nil{t.Fatal(e)}
 native,e:=writeArchive(s,nil,roots,f,archiveOptions{codec:archLZMA,workers:1});if e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
 verified,e:=verifyArchives([]string{path});if e!=nil||len(verified)!=1||verified[0].ID!=native.ID{t.Fatal("native archive verification",e)}
 hold,bhold:=newArchivePinned(),newArchivePinned();defer hold.close();defer bhold.close();p,e:=planArchive(s,nil,roots,false,archLZMA,1,hold,bhold,nil);if e!=nil{t.Fatal(e)}
 var records []rec580;var h packHandles;defer h.close();var input int64;at,cpu:=time.Now(),cpu580()
 for _,r:=range p.data{done:=s.beginRead();raw,_,e:=s.casReadOrVirtualH(r.sum,&h);if e!=nil||len(raw)!=int(r.n)||sha256.Sum256(raw)!=r.sum{done();t.Fatal("native record",e)};copyRaw:=bytes.Clone(raw);done();records=append(records,rec580{r,copyRaw});input+=int64(len(copyRaw))}
 t.Logf("native input=%d records=%d stock_stored=%d stock_archive_bytes=%d read_cpu=%s read_wall=%s",input,len(records),native.StoredContent,native.ArchiveBytes,cpu580()-cpu,time.Since(at))
 if input<archiveBlockBytes*2{t.Fatal("need at least two native data blocks")}
 stock:=make([]int,len(records));for i:=range stock{stock[i]=i}
 graphAt,graphCPU:=time.Now(),cpu580();g:=buildGraph580(records)
 similarity:=orderGraph580(records,g,false,manifests);locality:=orderGraph580(records,g,true,manifests)
 t.Logf("weighted_graph links=%d suppressed_features=%d graph_and_order_cpu=%s graph_and_order_wall=%s",g.links,g.skipped,cpu580()-graphCPU,time.Since(graphAt))
 for _,arm:=range []struct{name string;order []int}{{"stock",stock},{"weighted-feature-graph",similarity},{"weighted-feature-plus-file-adjacency",locality}}{
  var stored,tarBytes int64;var raw []byte;var pending []int;blockOf:=map[[32]byte]int{};var blockSizes []int64;start,cpu:=time.Now(),cpu580()
  finish:=func(){if len(raw)==0{return};b:=encodeArchiveBlock(raw,archLZMA);out,e:=decodeArchiveBlock(&b.archiveRow,b.data);if e!=nil||!bytes.Equal(out,raw){t.Fatal("native block exact",e)};offset:=0;for _,i:=range pending{n:=int(records[i].r.n);if sha256.Sum256(out[offset:offset+n])!=records[i].r.sum{t.Fatal("record exact")};if _,ok:=blockOf[records[i].r.sum];ok{t.Fatal("duplicate record")};blockOf[records[i].r.sum]=len(blockSizes);offset+=n};blockSizes=append(blockSizes,b.raw);stored+=b.stored;tarBytes+=512+((b.stored+511)/512)*512;raw=raw[:0];pending=pending[:0]}
  for _,i:=range arm.order{if len(raw)+len(records[i].raw)>archiveBlockBytes{finish()};raw=append(raw,records[i].raw...);pending=append(pending,i)};finish()
  if len(blockOf)!=len(records){t.Fatal("record membership")};if arm.name=="stock"&&stored!=native.StoredContent{t.Fatalf("stock payload mismatch %d vs %d",stored,native.StoredContent)}
  costs:=make([]int64,0,len(manifests));for _,m:=range manifests{seen:=map[int]bool{};var cost int64;for _,k:=range m{id,ok:=blockOf[k];if !ok{t.Fatal("file closure")};if !seen[id]{seen[id]=true;cost+=blockSizes[id]}};costs=append(costs,cost)};slices.Sort(costs)
  t.Logf("arm=%s blocks=%d stored=%d tar_content_bytes=%d file_content_decode_p50=%d p95=%d cpu=%s wall=%s",arm.name,len(blockSizes),stored,tarBytes,costs[len(costs)/2],costs[len(costs)*95/100],cpu580()-cpu,time.Since(start))
 }
 vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("native store deep",e,vr.Issues)}
 })}
}
