package main
import("archive/tar";"bytes";"compress/gzip";"crypto/sha256";"fmt";"io";"os";"path/filepath";"slices";"strings";"syscall";"testing";"time")
func cpu585()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
type arch585file struct{name string;body []byte}
func load585(t *testing.T,version string) []arch585file{
 f,e:=os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_585_TS"),version+".tgz"));if e!=nil{t.Fatal(e)};defer f.Close();g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer g.Close()
 r:=tar.NewReader(g);var files []arch585file;var total int64
 for{h,e:=r.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA{continue};if h.Size<256||h.Size>8<<20||total+h.Size>10<<20{continue};if !strings.HasPrefix(h.Name,"package/"){t.Fatal("corpus path")};b,e:=io.ReadAll(r);if e!=nil||int64(len(b))!=h.Size{t.Fatal("source exact",e)};files=append(files,arch585file{strings.TrimPrefix(h.Name,"package/"),b});total+=h.Size}
 if total<2<<20{t.Fatal("inadequate native block scale",version,total)};slices.SortFunc(files,func(a,b arch585file)int{return strings.Compare(a.name,b.name)});t.Logf("source_version=%s files=%d logical=%d",version,len(files),total);return files
}
// One feature per fixed 128-byte sample, using rolling Gear maximum; deduplicate repeated features inside each chunk.
func features585(b []byte) []uint64 {
 out:=make([]uint64,0,(len(b)+127)/128);var roll,hi uint64
 for i,v:=range b {roll=roll<<1+gearTable[v];hi=max(hi,roll);if (i+1)%128==0{out=append(out,hi);hi=0}}
 if len(b)%128!=0{out=append(out,hi)}
 slices.Sort(out);return slices.Compact(out)
}
type graph585 struct{edges []map[int]int;counts []int;skipped int;links int}
func buildGraph585(records []rec585)graph585 {
 g:=graph585{edges:make([]map[int]int,len(records)),counts:make([]int,len(records))}
 // Cap feature owner count to bound graph construction and de-emphasize common text fragments.
 const fanout=32
 buckets:=map[uint64][]int{}
 for i,r:=range records{g.edges[i]=map[int]int{};fs:=features585(r.raw);g.counts[i]=len(fs);for _,f:=range fs{v:=buckets[f];if len(v)<=fanout{buckets[f]=append(v,i)}}}
 for _,owners:=range buckets{if len(owners)>fanout{g.skipped++;continue};for i:=range owners{for j:=i+1;j<len(owners);j++{x,y:=owners[i],owners[j];g.edges[x][y]++;g.edges[y][x]++}}}
 for i:=range g.edges{for j,c:=range g.edges[i]{g.edges[i][j]=int(int64(c)*2000000/int64(max(1,g.counts[i]+g.counts[j])));g.links++}}
 return g
}
// A file's entire small record set is a locality cohort if its union is within cap.
func cohortBlocks585(records []rec585,g graph585,manifests [][][32]byte,capBytes int) ([][]int,int,int) {
 n:=len(records);parent:=make([]int,n);size:=make([]int,n);index:=map[[32]byte]int{}
 for i,r:=range records{parent[i]=i;size[i]=len(r.raw);index[r.r.sum]=i}
 var find func(int)int;find=func(i int)int{if parent[i]!=i{parent[i]=find(parent[i])};return parent[i]}
 merge:=func(ids []int){var roots []int;seen:=map[int]bool{};total:=0;for _,id:=range ids{r:=find(id);if !seen[r]{seen[r]=true;roots=append(roots,r);total+=size[r]}};if len(roots)<2||total>capBytes{return};slices.Sort(roots);root:=roots[0];for _,r:=range roots[1:]{parent[r]=root};size[root]=total}
 type fm struct{ids []int;bytes int;orig int};var fs []fm
 for i,m:=range manifests{seen:=map[int]bool{};var ids []int;var total int;for _,k:=range m{j,ok:=index[k];if !ok{panic("actual file closure")};if !seen[j]{seen[j]=true;ids=append(ids,j);total+=len(records[j].raw)}};fs=append(fs,fm{ids,total,i})}
 slices.SortStableFunc(fs,func(a,b fm)int{if a.bytes<b.bytes{return -1};if a.bytes>b.bytes{return 1};return a.orig-b.orig})
 for _,f:=range fs{
  if f.bytes<=capBytes {merge(f.ids);continue}
  var run []int;var total int
  for _,i:=range f.ids{if len(run)>0&&total+len(records[i].raw)>capBytes{merge(run);run=nil;total=0};run=append(run,i);total+=len(records[i].raw)}
  merge(run)
 }
 roots:=map[int][]int{};for i:=range records{r:=find(i);roots[r]=append(roots[r],i)}
 var order []int;for r:=range roots{order=append(order,r)};slices.Sort(order)
 edges:=map[int]map[int]int64{};for _,r:=range order{edges[r]=map[int]int64{}}
 for i,m:=range g.edges{a:=find(i);for j,v:=range m{b:=find(j);if a!=b{edges[a][b]+=int64(v)}}}
 full:=0;for _,f:=range fs{if len(f.ids)==0{continue};root:=find(f.ids[0]);all:=true;for _,i:=range f.ids[1:]{if find(i)!=root{all=false;break}};if all{full++}}
 // Cohorts remain indivisible: the encoder must respect these explicit block cuts.
 var blocks [][]int;var block []int;remain:=archiveBlockBytes;used:=map[int]bool{};score:=map[int]int64{}
 for len(used)<len(order){
  best:=-1;var bestScore int64=-1
  for _,r:=range order{if !used[r]&&size[r]<=remain&&(score[r]>bestScore||score[r]==bestScore&&(best<0||r<best)){best,bestScore=r,score[r]}}
  if best<0{if len(block)==0{panic("oversize group")};blocks=append(blocks,block);block=nil;remain=archiveBlockBytes;clear(score);continue}
  used[best]=true;block=append(block,roots[best]...);remain-=size[best]
  for r,w:=range edges[best]{if !used[r]{score[r]+=w}}
 }
 if len(block)>0{blocks=append(blocks,block)}
 return blocks,len(order),full
}
func stockBlocks585(records []rec585) [][]int{
 var blocks [][]int;var cur []int;n:=0
 for i,r:=range records{if len(cur)>0&&n+len(r.raw)>archiveBlockBytes{blocks=append(blocks,cur);cur=nil;n=0};cur=append(cur,i);n+=len(r.raw)}
 if len(cur)>0{blocks=append(blocks,cur)};return blocks
}
type rec585 struct{r archiveRec;raw []byte;}
func TestBacklogArchiveOrder585(t *testing.T){
 for _,mode:=range []string{"stable-path","version-renamed","heldout-renamed"}{t.Run(mode,func(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 var roots []archiveRoot;var manifests [][][32]byte
 versions:=[]string{"3.9.10","4.0.8","4.3.3"};if mode=="heldout-renamed"{versions=[]string{"2.0.9","2.0.10","2.1.4"}}
 for j,v:=range versions{
  files:=load585(t,v);prefix:="";if mode!="stable-path"{prefix=fmt.Sprintf("release%d/",j)}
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
 var records []rec585;var h packHandles;defer h.close();var input int64;at,cpu:=time.Now(),cpu585()
 for _,r:=range p.data{done:=s.beginRead();raw,_,e:=s.casReadOrVirtualH(r.sum,&h);if e!=nil||len(raw)!=int(r.n)||sha256.Sum256(raw)!=r.sum{done();t.Fatal("native record",e)};copyRaw:=bytes.Clone(raw);done();records=append(records,rec585{r,copyRaw});input+=int64(len(copyRaw))}
 t.Logf("native input=%d records=%d stock_stored=%d stock_archive_bytes=%d read_cpu=%s read_wall=%s",input,len(records),native.StoredContent,native.ArchiveBytes,cpu585()-cpu,time.Since(at))
 if input<archiveBlockBytes*2{t.Fatal("need at least two native data blocks")}
 graphAt,graphCPU:=time.Now(),cpu585();g:=buildGraph585(records)
 one,groupsOne,fullOne:=cohortBlocks585(records,g,manifests,2<<20);two,groupsTwo,fullTwo:=cohortBlocks585(records,g,manifests,4<<20)
 t.Logf("cohort_graph links=%d suppressed_features=%d groups_2m=%d wholly_grouped_files_2m=%d groups_4m=%d wholly_grouped_files_4m=%d files=%d cpu=%s wall=%s",g.links,g.skipped,groupsOne,fullOne,groupsTwo,fullTwo,len(manifests),cpu585()-graphCPU,time.Since(graphAt))
 for _,arm:=range []struct{name string;blocks [][]int}{{"stock",stockBlocks585(records)},{"cohort2m",one},{"cohort4m",two}}{
  var stored,tarBytes int64;var raw []byte;var pending []int;blockOf:=map[[32]byte]int{};var blockSizes []int64;start,cpu:=time.Now(),cpu585()
  finish:=func(){if len(raw)==0{return};b:=encodeArchiveBlock(raw,archLZMA);out,e:=decodeArchiveBlock(&b.archiveRow,b.data);if e!=nil||!bytes.Equal(out,raw){t.Fatal("native block exact",e)};offset:=0;for _,i:=range pending{n:=int(records[i].r.n);if sha256.Sum256(out[offset:offset+n])!=records[i].r.sum{t.Fatal("record exact")};if _,ok:=blockOf[records[i].r.sum];ok{t.Fatal("duplicate record")};blockOf[records[i].r.sum]=len(blockSizes);offset+=n};blockSizes=append(blockSizes,b.raw);stored+=b.stored;tarBytes+=512+((b.stored+511)/512)*512;raw=raw[:0];pending=pending[:0]}
  for _,ids:=range arm.blocks{for _,i:=range ids{raw=append(raw,records[i].raw...);pending=append(pending,i)};if len(raw)>archiveBlockBytes{t.Fatal("block budget")};finish()}
  if len(blockOf)!=len(records){t.Fatal("record membership")};if arm.name=="stock"&&stored!=native.StoredContent{t.Fatalf("stock payload mismatch %d vs %d",stored,native.StoredContent)}
  costs:=make([]int64,0,len(manifests));for _,m:=range manifests{seen:=map[int]bool{};var cost int64;for _,k:=range m{id,ok:=blockOf[k];if !ok{t.Fatal("file closure")};if !seen[id]{seen[id]=true;cost+=blockSizes[id]}};costs=append(costs,cost)};slices.Sort(costs)
  t.Logf("arm=%s blocks=%d stored=%d tar_content_bytes=%d file_content_decode_p50=%d p95=%d cpu=%s wall=%s",arm.name,len(blockSizes),stored,tarBytes,costs[len(costs)/2],costs[len(costs)*95/100],cpu585()-cpu,time.Since(start))
 }
 vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("native store deep",e,vr.Issues)}
 })}
}
