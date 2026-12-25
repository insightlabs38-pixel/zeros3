package main
import("archive/tar";"bytes";"compress/gzip";"crypto/sha256";"encoding/hex";"encoding/json";"os/exec";"sort";"fmt";"io";"os";"path/filepath";"slices";"strings";"syscall";"testing";"time")
func cpu590()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
type arch590file struct{name string;body []byte}
func load590(t *testing.T,version string) []arch590file{
 f,e:=os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_590_TS"),version+".tgz"));if e!=nil{t.Fatal(e)};defer f.Close();g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer g.Close()
 r:=tar.NewReader(g);var files []arch590file;var total int64
 for{h,e:=r.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA{continue};if h.Size<256||h.Size>8<<20||total+h.Size>10<<20{continue};if !strings.HasPrefix(h.Name,"package/"){t.Fatal("corpus path")};b,e:=io.ReadAll(r);if e!=nil||int64(len(b))!=h.Size{t.Fatal("source exact",e)};files=append(files,arch590file{strings.TrimPrefix(h.Name,"package/"),b});total+=h.Size}
 if total<2<<20{t.Fatal("inadequate native block scale",version,total)};slices.SortFunc(files,func(a,b arch590file)int{return strings.Compare(a.name,b.name)});t.Logf("source_version=%s files=%d logical=%d",version,len(files),total);return files
}
// One feature per fixed 128-byte sample, using rolling Gear maximum; deduplicate repeated features inside each chunk.
func features590(b []byte) []uint64 {
 out:=make([]uint64,0,(len(b)+127)/128);var roll,hi uint64
 for i,v:=range b {roll=roll<<1+gearTable[v];hi=max(hi,roll);if (i+1)%128==0{out=append(out,hi);hi=0}}
 if len(b)%128!=0{out=append(out,hi)}
 slices.Sort(out);return slices.Compact(out)
}
type graph590 struct{edges []map[int]int;counts []int;skipped int;links int}
func buildGraph590(records []rec590)graph590 {
 g:=graph590{edges:make([]map[int]int,len(records)),counts:make([]int,len(records))}
 // Cap feature owner count to bound graph construction and de-emphasize common text fragments.
 const fanout=32
 buckets:=map[uint64][]int{}
 for i,r:=range records{g.edges[i]=map[int]int{};fs:=features590(r.raw);g.counts[i]=len(fs);for _,f:=range fs{v:=buckets[f];if len(v)<=fanout{buckets[f]=append(v,i)}}}
 for _,owners:=range buckets{if len(owners)>fanout{g.skipped++;continue};for i:=range owners{for j:=i+1;j<len(owners);j++{x,y:=owners[i],owners[j];g.edges[x][y]++;g.edges[y][x]++}}}
 for i:=range g.edges{for j,c:=range g.edges[i]{g.edges[i][j]=int(int64(c)*2000000/int64(max(1,g.counts[i]+g.counts[j])));g.links++}}
 return g
}
// A file's entire small record set is a locality cohort if its union is within cap.
func cohortBlocks590(records []rec590,g graph590,manifests [][][32]byte,capBytes int) ([][]int,int,int) {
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
func stockBlocks590(records []rec590) [][]int{
 var blocks [][]int;var cur []int;n:=0
 for i,r:=range records{if len(cur)>0&&n+len(r.raw)>archiveBlockBytes{blocks=append(blocks,cur);cur=nil;n=0};cur=append(cur,i);n+=len(r.raw)}
 if len(cur)>0{blocks=append(blocks,cur)};return blocks
}
type rec590 struct{r archiveRec;raw []byte;}
func TestBacklogArchiveAdmit599(t *testing.T){
 for _,mode:=range []string{"version-renamed","stable-path","heldout-renamed","heldout-stable-path"}{t.Run(mode,func(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 var roots []archiveRoot;var manifests [][][32]byte;var manifestKeys []string
 versions:=[]string{"3.9.10","4.0.8","4.3.3"};if strings.HasPrefix(mode,"heldout"){versions=[]string{"2.0.9","2.0.10","2.1.4"}}
 for j,v:=range versions{
  files:=load590(t,v);prefix:="";if !strings.HasSuffix(mode,"stable-path"){prefix=fmt.Sprintf("release%d/",j)}
  for _,x:=range files{done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(x.body),true,ingestOptions{size:int64(len(x.body)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",prefix+x.name,ing,"application/octet-stream",nil,putCondition{})};done();if e!=nil{t.Fatal(e)}}
  entries,e:=s.captureSnapshotEntries("b",strings.TrimSuffix(prefix,"/"));if e!=nil||len(entries)==0{t.Fatal(e)}
  d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b",SourcePrefix:strings.TrimSuffix(prefix,"/"),Entries:entries}
  if e=s.publishSnapshot(d);e!=nil{t.Fatal(e)};roots=append(roots,archiveRoot{Kind:"snapshot",ID:d.SnapshotID})
  for _,x:=range entries{sha,e:=decodeHexSHA256(x.ManifestSHA256);if e!=nil{t.Fatal(e)};_,m,e:=s.readBundleManifest(bundleManifestRef{x.ManifestUUID,sha});if e!=nil{t.Fatal(e)};var sums [][32]byte;for _,r:=range m.Chunks{k,e:=decodeHexSHA256(r.SHA256);if e!=nil{t.Fatal(e)};sums=append(sums,k)};if len(sums)>0{manifests=append(manifests,sums);manifestKeys=append(manifestKeys,x.Key)}}
 }
 // Write the actual current portable archive and run its independent native verifier.
 path:=filepath.Join(t.TempDir(),"baseline.tar");f,e:=os.Create(path);if e!=nil{t.Fatal(e)}
 native,e:=writeArchive(s,nil,roots,f,archiveOptions{codec:archLZMA,workers:1});if e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
 verified,e:=verifyArchives([]string{path});if e!=nil||len(verified)!=1||verified[0].ID!=native.ID{t.Fatal("native archive verification",e)}
 hold,bhold:=newArchivePinned(),newArchivePinned();defer hold.close();defer bhold.close();p,e:=planArchive(s,nil,roots,false,archLZMA,1,hold,bhold,nil);if e!=nil{t.Fatal(e)}
 var records []rec590;var h packHandles;defer h.close();var input int64;at,cpu:=time.Now(),cpu590()
 for _,r:=range p.data{done:=s.beginRead();raw,_,e:=s.casReadOrVirtualH(r.sum,&h);if e!=nil||len(raw)!=int(r.n)||sha256.Sum256(raw)!=r.sum{done();t.Fatal("native record",e)};copyRaw:=bytes.Clone(raw);done();records=append(records,rec590{r,copyRaw});input+=int64(len(copyRaw))}
 t.Logf("native input=%d records=%d stock_stored=%d stock_archive_bytes=%d read_cpu=%s read_wall=%s",input,len(records),native.StoredContent,native.ArchiveBytes,cpu590()-cpu,time.Since(at))
 if input<archiveBlockBytes*2{t.Fatal("need at least two native data blocks")}
 graphAt,graphCPU:=time.Now(),cpu590();g:=buildGraph590(records)
 selected,groups,full:=cohortBlocks590(records,g,manifests,2<<20)
 t.Logf("cohort_graph groups=%d wholly_grouped_files=%d files=%d cpu=%s wall=%s",groups,full,len(manifests),cpu590()-graphCPU,time.Since(graphAt))

 // Frozen trial ranks two complete proposed block geometries on aligned deterministic contiguous samples.
 // Sample cost is distinct from full read/graph construction; no estimate of physical read I/O savings.
 stock:=stockBlocks590(records)
 for _,fraction:=range []int{16,8}{
  for _,phase:=range []int{0,1}{
   measure:=func(blocks [][]int)(int64,int64,time.Duration){start:=cpu590();var stored,input int64
    for _,ids:=range blocks{var raw []byte;for _,i:=range ids{b:=records[i].raw;n:=max(1,len(b)/fraction);off:=0;if phase==1{off=(len(b)-n)/2};raw=append(raw,b[off:off+n]...)}
     enc:=encodeArchiveBlock(raw,archLZMA);decoded,e:=decodeArchiveBlock(&enc.archiveRow,enc.data);if e!=nil||!bytes.Equal(raw,decoded){t.Fatal("sample roundtrip",e)};stored+=enc.stored;input+=int64(len(raw))}
    return stored,input,cpu590()-start}
   sa,ai,ac:=measure(stock);sb,bi,bc:=measure(selected);if ai!=bi{t.Fatal("unequal sample input")}
   t.Logf("sample denominator=%d phase=%d bytes=%d stock=%d proposed=%d ratio=%.6f cpu_stock=%s cpu_proposed=%s predicted_saving_ge10=%v",fraction,phase,ai,sa,sb,float64(sb)/float64(sa),ac,bc,sb*10<=sa*9)
  }
 }

 // 2025 Boffa et al. metadata-based PPC motivates a graph-free reversed-component path order.
 // A chunk is emitted on first encounter; no bytes, logical IDs, or native proof change.
 reversePath:=func(k string)string{p:=strings.Split(k,"/");slices.Reverse(p);return strings.Join(p,"/")}
 pathAt:=cpu590();keys:=make([]int,len(manifests));pathKeys:=make([]string,len(manifests));for i:=range keys{keys[i]=i;pathKeys[i]=reversePath(manifestKeys[i])}
 slices.SortStableFunc(keys,func(a,b int)int{return strings.Compare(pathKeys[a],pathKeys[b])})
 ordinal:=make(map[[32]byte]int,len(records));for i,r:=range records{ordinal[r.r.sum]=i}
 seenPath:=make([]bool,len(records));var pathBlocks [][]int;var pathBlock []int;pathUsed:=0
 addPath:=func(i int){if seenPath[i]{return};seenPath[i]=true;n:=len(records[i].raw);if len(pathBlock)>0&&pathUsed+n>archiveBlockBytes{pathBlocks=append(pathBlocks,pathBlock);pathBlock=nil;pathUsed=0};pathBlock=append(pathBlock,i);pathUsed+=n}
 for _,i:=range keys{for _,k:=range manifests[i]{j,ok:=ordinal[k];if !ok{t.Fatal("path closure")};addPath(j)}}
 for i:=range records{addPath(i)};if len(pathBlock)>0{pathBlocks=append(pathBlocks,pathBlock)}
 pathCPU:=cpu590()-pathAt;pathAt=cpu590();var pathStored int64;pathSizes:=make([]int64,len(pathBlocks));pathOf:=map[[32]byte]int{}
 for j,ids:=range pathBlocks{var raw []byte;for _,i:=range ids{raw=append(raw,records[i].raw...);pathOf[records[i].r.sum]=j};enc:=encodeArchiveBlock(raw,archLZMA);decoded,e:=decodeArchiveBlock(&enc.archiveRow,enc.data);if e!=nil||!bytes.Equal(decoded,raw){t.Fatal("path full exact",e)};pathStored+=enc.stored;pathSizes[j]=enc.raw}
 if len(pathOf)!=len(records){t.Fatal("path full closure")}
 var pathCosts []int64;for _,m:=range manifests{seen:=map[int]bool{};var n int64;for _,k:=range m{j,ok:=pathOf[k];if !ok{t.Fatal("path file closure")};if !seen[j]{n+=pathSizes[j];seen[j]=true}};pathCosts=append(pathCosts,n)};slices.Sort(pathCosts)
 t.Logf("path_full_payload_only=%d blocks=%d p95_content_decoded=%d plan_cpu=%s encode_decode_cpu=%s",pathStored,len(pathBlocks),pathCosts[len(pathCosts)*95/100],pathCPU,cpu590()-pathAt)
 orig,e:=os.Open(path);if e!=nil{t.Fatal(e)};defer orig.Close();fi,e:=orig.Stat();if e!=nil{t.Fatal(e)}
 a,e:=openArchive(orig,fi.Size(),"stock");if e!=nil{t.Fatal(e)}
 // Reference container preserves all native canonical metadata and record numbering.
 type member590 struct{Path string `json:"path"`;Kind string `json:"kind"`;Codec uint8 `json:"codec"`;Raw int64 `json:"raw"`;Stored int64 `json:"stored"`;First uint64 `json:"first"`;Count uint32 `json:"count"`;SHA string `json:"sha256"`;Ord []int `json:"ord,omitempty"`}
 var dir []member590
 dest:=filepath.Join(t.TempDir(),"ref.tar");fref,e:=os.Create(dest);if e!=nil{t.Fatal(e)};tw:=tar.NewWriter(fref)
 put:=func(name string,b []byte){if e:=tw.WriteHeader(&tar.Header{Name:name,Mode:0444,Size:int64(len(b)),Typeflag:tar.TypeReg,ModTime:time.Unix(0,0),Format:tar.FormatUSTAR});e!=nil{t.Fatal(e)};if _,e=tw.Write(b);e!=nil{t.Fatal(e)}}
 for j,row:=range a.rows {
  if row.typ==archMemberBlock && row.first<uint64(len(records)){continue}
  kind:=map[uint8]string{archMemberText:"stock-text",archMemberHeader:"header",archMemberRecords:"records",archMemberCatalog:"catalog",archMemberBlock:"metadata"}[row.typ];if kind==""{t.Fatal("unknown stock row")}
  data,e:=a.member(&row);if e!=nil{t.Fatal(e)};name:=fmt.Sprintf("ref/copy/%06d.bin",j);put(name,data)
  dir=append(dir,member590{name,kind,row.codec,row.raw,row.stored,row.first,row.count,hex.EncodeToString(row.sha[:]),nil})
 }
 var contentBytes int64;var blockSizes []int64;blockOf:=map[[32]byte]int{}
 for j,ids:=range selected{var raw []byte;for _,i:=range ids{raw=append(raw,records[i].raw...);blockOf[records[i].r.sum]=j};if len(raw)>archiveBlockBytes{t.Fatal("block cap")};b:=encodeArchiveBlock(raw,archLZMA);decoded,e:=decodeArchiveBlock(&b.archiveRow,b.data);if e!=nil||!bytes.Equal(decoded,raw){t.Fatal("native block exact",e)}
  name:=fmt.Sprintf("ref/data/%06d.bin",j);put(name,b.data);dir=append(dir,member590{name,"data",b.codec,b.raw,b.stored,0,uint32(len(ids)),hex.EncodeToString(b.sha[:]),ids});blockSizes=append(blockSizes,b.raw);contentBytes+=b.stored}
 if len(blockOf)!=len(records){t.Fatal("record closure")}
 meta,e:=json.Marshal(struct{Format string `json:"format"`;Records uint64 `json:"records"`;Members []member590 `json:"members"`}{"ZeroS3-order-reference-v1",a.hdr.Records,dir});if e!=nil{t.Fatal(e)};put("ref/directory.json",meta)
 digest:=sha256.Sum256(meta);put("ref/directory.sha256",[]byte(hex.EncodeToString(digest[:])))
 reader,e:=os.ReadFile(os.Getenv("ZEROS3_BACKLOG_590_READER"));if e!=nil{t.Fatal(e)};put("ref/verify.py",reader)
 put("ref/README.txt",[]byte("Experimental permutation-indexed archive reference. Run the included verify.py with the tar filename. Not a native ZeroS3 portable archive. No actual format adoption.\n"))
 if e=tw.Close();e!=nil{t.Fatal(e)};if e=fref.Close();e!=nil{t.Fatal(e)}
 // Independent expected snapshot set receipts derived from current native roots, not from the candidate directory.
 expected:=map[string]string{}
 for _,root:=range roots{d,e:=s.readSnapshot(root.ID);if e!=nil{t.Fatal(e)};var lines []string;for _,v:=range d.Entries{sha,e:=decodeHexSHA256(v.ManifestSHA256);if e!=nil{t.Fatal(e)};_,m,e:=s.readBundleManifest(bundleManifestRef{v.ManifestUUID,sha});if e!=nil{t.Fatal(e)};lines=append(lines,v.Key+"\x00"+m.ObjectSHA256+"\n")};sort.Strings(lines);h:=sha256.New();for _,v:=range lines{h.Write([]byte(v))};expected[root.ID]=hex.EncodeToString(h.Sum(nil))}
 pc:=exec.Command("python",os.Getenv("ZEROS3_BACKLOG_590_READER"),dest);result,e:=pc.CombinedOutput();if e!=nil{t.Fatalf("independent portable reader: %v %s",e,result)};var actual map[string]string;if e=json.Unmarshal(result,&actual);e!=nil{t.Fatal(e,string(result))};if len(actual)!=len(expected){t.Fatal("actual root count")};for k,w:=range expected{if actual[k]!=w{t.Fatal("exact root receipt",k)}}
 // Baseline cold object cost uses the same exact manifest rows on the stock canonical geometry.
 stockOf:=map[[32]byte]int{};stockSizes:=make([]int64,len(stock));for j,ids:=range stock{for _,i:=range ids{stockOf[records[i].r.sum]=j;stockSizes[j]+=int64(len(records[i].raw))}}
 var stockCosts []int64;for _,m:=range manifests{seen:=map[int]bool{};var n int64;for _,k:=range m{j,ok:=stockOf[k];if !ok{t.Fatal("stock closure")};if !seen[j]{n+=stockSizes[j];seen[j]=true}};stockCosts=append(stockCosts,n)};slices.Sort(stockCosts);t.Logf("stock_p95_content_decoded=%d",stockCosts[len(stockCosts)*95/100])
 stat,e:=os.Stat(dest);if e!=nil{t.Fatal(e)}
 costs:=[]int64{};for _,m:=range manifests{seen:=map[int]bool{};var c int64;for _,k:=range m{j,ok:=blockOf[k];if !ok{t.Fatal("file closure")};if !seen[j]{seen[j]=true;c+=blockSizes[j]}};costs=append(costs,c)};slices.Sort(costs)
 t.Logf("portable_reference native_archive_bytes=%d reference_tar_bytes=%d content_bytes=%d directory_bytes=%d portable_reader_bytes=%d roots=%d p95_content_decoded=%d verified_root_receipts=%v",native.ArchiveBytes,stat.Size(),contentBytes,len(meta),len(reader),len(actual),costs[len(costs)*95/100],actual)

 vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("native store deep",e,vr.Issues)}
 })}
}
