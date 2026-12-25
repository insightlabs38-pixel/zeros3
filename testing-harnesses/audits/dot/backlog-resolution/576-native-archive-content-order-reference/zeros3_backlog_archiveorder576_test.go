package main
import("archive/tar";"bytes";"cmp";"compress/gzip";"crypto/sha256";"encoding/binary";"fmt";"io";"math/bits";"os";"path/filepath";"slices";"strings";"syscall";"testing";"time")
func cpu576()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
type arch576file struct{name string;body []byte}
func load576(t *testing.T,version string) []arch576file{
 f,e:=os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_576_TS"),version+".tgz"));if e!=nil{t.Fatal(e)};defer f.Close();g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer g.Close()
 r:=tar.NewReader(g);var files []arch576file;var total int64
 for{h,e:=r.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA{continue};if h.Size<256||h.Size>8<<20||total+h.Size>10<<20{continue};if !strings.HasPrefix(h.Name,"package/"){t.Fatal("corpus path")};b,e:=io.ReadAll(r);if e!=nil||int64(len(b))!=h.Size{t.Fatal("source exact",e)};files=append(files,arch576file{strings.TrimPrefix(h.Name,"package/"),b});total+=h.Size}
 if total<4<<20{t.Fatal("inadequate native block scale",version,total)};slices.SortFunc(files,func(a,b arch576file)int{return strings.Compare(a.name,b.name)});t.Logf("source_version=%s files=%d logical=%d",version,len(files),total);return files
}
func hash576(x uint64)uint64{x^=x>>30;x*=0xbf58476d1ce4e5b9;x^=x>>27;x*=0x94d049bb133111eb;return x^(x>>31)}
func sketch576(b []byte)(s [4]uint64){
 for i:=range s{s[i]=^uint64(0)}
 for i:=0;i+8<=len(b);i++{x:=hash576(binary.LittleEndian.Uint64(b[i:]));for j:=range s{v:=bits.RotateLeft64(x,j*17);if v<s[j]{s[j]=v}}}
 return
}
type rec576 struct{r archiveRec;raw []byte;sk [4]uint64}
func TestBacklogArchiveOrder576(t *testing.T){
 for _,mode:=range []string{"stable-path","version-renamed"}{t.Run(mode,func(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 var roots []archiveRoot;var manifests [][][32]byte
 for j,v:=range []string{"3.9.10","4.0.8","4.3.3"}{
  files:=load576(t,v);prefix:="";if mode=="version-renamed"{prefix=fmt.Sprintf("release%d/",j)}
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
 var records []rec576;var h packHandles;defer h.close();var input int64;at,cpu:=time.Now(),cpu576()
 for _,r:=range p.data{done:=s.beginRead();raw,_,e:=s.casReadOrVirtualH(r.sum,&h);if e!=nil||len(raw)!=int(r.n)||sha256.Sum256(raw)!=r.sum{done();t.Fatal("native record",e)};copyRaw:=bytes.Clone(raw);done();records=append(records,rec576{r,copyRaw,sketch576(copyRaw)});input+=int64(len(copyRaw))}
 t.Logf("native input=%d records=%d stock_stored=%d stock_archive_bytes=%d sketch_cpu=%s sketch_wall=%s",input,len(records),native.StoredContent,native.ArchiveBytes,cpu576()-cpu,time.Since(at))
 if input<archiveBlockBytes*2{t.Fatal("need at least two native data blocks")}
 stock:=make([]int,len(records));for i:=range stock{stock[i]=i}
 sortOrder:=slices.Clone(stock);slices.SortFunc(sortOrder,func(a,b int)int{return cmp.Or(cmp.Compare(records[a].sk[0],records[b].sk[0]),cmp.Compare(records[a].sk[1],records[b].sk[1]),cmp.Compare(a,b))})
 // Union only pairs sharing a two-minimum band; cap group payload at one native block.
 parent:=slices.Clone(stock);sizes:=make([]int,len(stock));for i:=range sizes{sizes[i]=len(records[i].raw)}
 var find func(int)int;find=func(i int)int{if parent[i]!=i{parent[i]=find(parent[i])};return parent[i]}
 type band576 struct{band uint8;a,b uint64};prev:=map[band576]int{}
 for i,r:=range records{if len(r.raw)<8{continue};for bn:=0;bn<2;bn++{k:=band576{uint8(bn),r.sk[2*bn],r.sk[2*bn+1]};if old,ok:=prev[k];ok{x,y:=find(i),find(old);if x!=y&&sizes[x]+sizes[y]<=archiveBlockBytes{if x>y{x,y=y,x};parent[y]=x;sizes[x]+=sizes[y]}};prev[k]=i}}
 cluster:=slices.Clone(stock);slices.SortFunc(cluster,func(a,b int)int{return cmp.Or(cmp.Compare(find(a),find(b)),cmp.Compare(a,b))})
 groups:=0;for i:=range parent{if find(i)==i{groups++}};t.Logf("cluster_groups=%d records=%d",groups,len(records))
 for _,arm:=range []struct{name string;order []int}{{"stock",stock},{"sketch-sort",sortOrder},{"paired-band-clusters",cluster}}{
  var stored,tarBytes int64;var raw []byte;var pending []int;blockOf:=map[[32]byte]int{};var blockSizes []int64;start,cpu:=time.Now(),cpu576()
  finish:=func(){if len(raw)==0{return};b:=encodeArchiveBlock(raw,archLZMA);out,e:=decodeArchiveBlock(&b.archiveRow,b.data);if e!=nil||!bytes.Equal(out,raw){t.Fatal("native block exact",e)};offset:=0;for _,i:=range pending{n:=int(records[i].r.n);if sha256.Sum256(out[offset:offset+n])!=records[i].r.sum{t.Fatal("record exact")};if _,ok:=blockOf[records[i].r.sum];ok{t.Fatal("duplicate record")};blockOf[records[i].r.sum]=len(blockSizes);offset+=n};blockSizes=append(blockSizes,b.raw);stored+=b.stored;tarBytes+=512+((b.stored+511)/512)*512;raw=raw[:0];pending=pending[:0]}
  for _,i:=range arm.order{if len(raw)+len(records[i].raw)>archiveBlockBytes{finish()};raw=append(raw,records[i].raw...);pending=append(pending,i)};finish()
  if len(blockOf)!=len(records){t.Fatal("record membership")};if arm.name=="stock"&&stored!=native.StoredContent{t.Fatalf("stock payload mismatch %d vs %d",stored,native.StoredContent)}
  costs:=make([]int64,0,len(manifests));for _,m:=range manifests{seen:=map[int]bool{};var cost int64;for _,k:=range m{id,ok:=blockOf[k];if !ok{t.Fatal("file closure")};if !seen[id]{seen[id]=true;cost+=blockSizes[id]}};costs=append(costs,cost)};slices.Sort(costs)
  t.Logf("arm=%s blocks=%d stored=%d tar_content_bytes=%d file_content_decode_p50=%d p95=%d cpu=%s wall=%s",arm.name,len(blockSizes),stored,tarBytes,costs[len(costs)/2],costs[len(costs)*95/100],cpu576()-cpu,time.Since(start))
 }
 vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("native store deep",e,vr.Issues)}
 })}
}
