package main
import("archive/tar";"encoding/binary";"bytes";"compress/gzip";"crypto/sha256";"fmt";"io";"os";"path/filepath";"runtime";"syscall";"testing";"time")
var archiveCompare606 bool
func cpu606()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func source606(t *testing.T,version string,n int)[][]byte{
 f,e:=os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_606_TS"),version+".tgz"));if e!=nil{t.Fatal(e)};defer f.Close();g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer g.Close();r:=tar.NewReader(g)
 out:=make([][]byte,0,n)
 for len(out)<n{h,e:=r.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA{continue}
  for h.Size>0&&len(out)<n{size:=min(int64(1024),h.Size);b:=make([]byte,size);if _,e=io.ReadFull(r,b);e!=nil{t.Fatal(e)};h.Size-=size;if size>=256{out=append(out,b)}}
 }
 if len(out)!=n{t.Fatal("not enough real source pieces",len(out),n)};return out
}
func TestBacklogArchiveCompare606(t *testing.T){
 for _,n:=range []int{2048,8192}{t.Run(fmt.Sprint(n),func(t *testing.T){
  originals:=source606(t,"4.3.3",n);changed:=source606(t,"4.0.8",n/8)
  s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
  var roots []archiveRoot
  for round,bodies:=range [][][]byte{originals,changed}{for i,b:=range bodies{var meta map[string]string;if i%2==0{meta=map[string]string{"source":"TypeScript","source-release":[]string{"4.3.3","4.0.8"}[round],"piece-index":fmt.Sprint(i),"class":"controlled-metadata"}};done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(b),true,ingestOptions{size:int64(len(b)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",fmt.Sprintf("src/piece-%06d",i),ing,"application/octet-stream",meta,putCondition{})};done();if e!=nil{t.Fatal(e)}}
   v:="3.9.10";if round==1{v="4.0.8"}
   large,e:=os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_606_TS"),v+".tgz"));if e!=nil{t.Fatal(e)}
   done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(large),true,ingestOptions{size:int64(len(large)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b","src/large-complete-package.tgz",ing,"application/gzip",nil,putCondition{})};done();if e!=nil{t.Fatal(e)}
   entries,e:=s.captureSnapshotEntries("b","src");if e!=nil||len(entries)!=n+1{t.Fatal("capture",e,len(entries))};d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b",SourcePrefix:"src",Entries:entries}
   if e=s.publishSnapshot(d);e!=nil{t.Fatal(e)};roots=append(roots,archiveRoot{Kind:"snapshot",ID:d.SnapshotID});t.Logf("actual_snapshot round=%d entries=%d",round,len(entries))
  }
  var volume []byte;for _,b:=range originals[:min(1024,n)]{volume=append(volume,b...)};volume=volume[:len(volume)/4096*4096];v,e:=s.VolumeImport(bytes.NewReader(volume),int64(len(volume)),VolumeGeometry{});if e!=nil{t.Fatal("volume",e)};roots=append(roots,archiveRoot{Kind:"volume",ID:v.Volume,Generation:v.Gen})
  tr,e:=s.fileTreeNew();if e!=nil{t.Fatal(e)};fh,e:=tr.OpenFile("real.bin",os.O_CREATE|os.O_RDWR,0o644);if e!=nil{t.Fatal(e)};if k,e:=fh.WriteAt(volume[:min(len(volume),64<<10)],0);e!=nil||k!=min(len(volume),64<<10){t.Fatal("tree write",e)};if e=fh.Close();e!=nil{t.Fatal(e)};tree,e:=tr.Commit();if e!=nil{t.Fatal(e)};if e=tr.Close();e!=nil{t.Fatal(e)};roots=append(roots,archiveRoot{Kind:"tree",ID:tree.Tree,Generation:tree.Gen})
  path:=filepath.Join(t.TempDir(),"stock.tar");f,e:=os.Create(path);if e!=nil{t.Fatal(e)};st,e:=writeArchive(s,nil,roots,f,archiveOptions{codec:archGzip,workers:1});if e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
  for round:=0;round<3;round++{for j:=0;j<2;j++{arm:=(round+j)%2;archiveCompare606=arm==1;runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);cpu,start:=cpu606(),time.Now();vr,e:=verifyArchives([]string{path});runtime.ReadMemStats(&b);if e!=nil||len(vr)!=1||vr[0].ID!=st.ID{t.Fatal("native independent complete exact archive",e)}
    t.Logf("native_verify n=%d round=%d arm=%d bytes=%d allocation=%d allocs=%d cpu=%s wall=%s archive_id=%s",n,round,arm,st.ArchiveBytes,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,cpu606()-cpu,time.Since(start),st.ID)
  }};archiveCompare606=false
  vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("native store deep",e,vr.Issues)}
 })}
}

// Identical canonical byte comparison without materializing a second full list.
// Preserve ordering, SHA, length, kind, base, both reserved zero bytes, and exact total length.
func compareCanonicalRecords606(p *archivePlanner,have []byte)bool{
 n:=int64(len(p.data))+int64(len(p.meta))+int64(len(p.ext));if int64(len(have))!=n*archiveRecSize{return false}
 var row [archiveRecSize]byte;at:=0
 for _,list:=range [][]archiveRec{p.data,p.meta,p.ext}{for _,r:=range list{copy(row[:32],r.sum[:]);binary.BigEndian.PutUint32(row[32:36],r.n);row[36]=r.kind;row[37]=r.base;if !bytes.Equal(row[:],have[at:at+archiveRecSize]){return false};at+=archiveRecSize}}
 return true
}
func TestBacklogArchiveCompareVector606(t *testing.T){
 for _,n:=range []int{250000,1000000}{
  p:=&archivePlanner{data:make([]archiveRec,n)}
  var key [8]byte;for i:=range p.data{binary.LittleEndian.PutUint64(key[:],uint64(i));p.data[i]=archiveRec{sum:sha256.Sum256(key[:]),n:uint32(1024+i%4096),kind:archChunk}}
  have:=p.recordList()
  for round:=0;round<3;round++{for j:=0;j<2;j++{arm:=(round+j)%2;runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);cpu,start:=cpu606(),time.Now();ok:=false
   if arm==0{ok=bytes.Equal(p.recordList(),have)}else{ok=compareCanonicalRecords606(p,have)};runtime.ReadMemStats(&b);if !ok{t.Fatal("same exact canonical record list")}
   t.Logf("vector n=%d arm=%d round=%d bytes=%d allocation=%d allocs=%d cpu=%s wall=%s",n,arm,round,len(have),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,cpu606()-cpu,time.Since(start))
  }}
 }
}
