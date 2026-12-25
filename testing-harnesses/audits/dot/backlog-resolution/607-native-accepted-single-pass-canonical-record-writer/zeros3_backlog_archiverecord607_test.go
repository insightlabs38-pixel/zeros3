package main
import("archive/tar";"encoding/binary";"bytes";"compress/gzip";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"runtime";"syscall";"testing";"time")
func cpu607()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func source607(t *testing.T,version string,n int)[][]byte{
 f,e:=os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_607_TS"),version+".tgz"));if e!=nil{t.Fatal(e)};defer f.Close();g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer g.Close();r:=tar.NewReader(g)
 out:=make([][]byte,0,n)
 for len(out)<n{h,e:=r.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA{continue}
  for h.Size>0&&len(out)<n{size:=min(int64(1024),h.Size);b:=make([]byte,size);if _,e=io.ReadFull(r,b);e!=nil{t.Fatal(e)};h.Size-=size;if size>=256{out=append(out,b)}}
 }
 if len(out)!=n{t.Fatal("not enough real source pieces",len(out),n)};return out
}
func TestBacklogArchiveRecords607(t *testing.T){
 for _,n:=range []int{2048,8192}{t.Run(fmt.Sprint(n),func(t *testing.T){
  originals:=source607(t,"4.3.3",n);changed:=source607(t,"4.0.8",n/8)
  s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
  var roots []archiveRoot
  for round,bodies:=range [][][]byte{originals,changed}{for i,b:=range bodies{var meta map[string]string;if i%2==0{meta=map[string]string{"source":"TypeScript","source-release":[]string{"4.3.3","4.0.8"}[round],"piece-index":fmt.Sprint(i),"class":"controlled-metadata"}};done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(b),true,ingestOptions{size:int64(len(b)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",fmt.Sprintf("src/piece-%06d",i),ing,"application/octet-stream",meta,putCondition{})};done();if e!=nil{t.Fatal(e)}}
   v:="3.9.10";if round==1{v="4.0.8"}
   large,e:=os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_607_TS"),v+".tgz"));if e!=nil{t.Fatal(e)}
   done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(large),true,ingestOptions{size:int64(len(large)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b","src/large-complete-package.tgz",ing,"application/gzip",nil,putCondition{})};done();if e!=nil{t.Fatal(e)}
   for _,v:=range []struct{k string;b []byte}{{"src/empty",nil},{"src/single",[]byte("actual short record")}}{done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(v.b),true,ingestOptions{size:int64(len(v.b)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",v.k,ing,"application/octet-stream",map[string]string{"phase":fmt.Sprint(round)},putCondition{})};done();if e!=nil{t.Fatal(e)}}
   entries,e:=s.captureSnapshotEntries("b","src");if e!=nil||len(entries)!=n+3{t.Fatal("capture",e,len(entries))};d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b",SourcePrefix:"src",Entries:entries}
   if e=s.publishSnapshot(d);e!=nil{t.Fatal(e)};roots=append(roots,archiveRoot{Kind:"snapshot",ID:d.SnapshotID});t.Logf("actual_snapshot round=%d entries=%d",round,len(entries))
  }
  var volume []byte;for _,b:=range originals[:min(1024,n)]{volume=append(volume,b...)};volume=volume[:len(volume)/4096*4096];v,e:=s.VolumeImport(bytes.NewReader(volume),int64(len(volume)),VolumeGeometry{});if e!=nil{t.Fatal("volume",e)};roots=append(roots,archiveRoot{Kind:"volume",ID:v.Volume,Generation:v.Gen})
  tr,e:=s.fileTreeNew();if e!=nil{t.Fatal(e)};fh,e:=tr.OpenFile("real.bin",os.O_CREATE|os.O_RDWR,0o644);if e!=nil{t.Fatal(e)};if k,e:=fh.WriteAt(volume[:min(len(volume),64<<10)],0);e!=nil||k!=min(len(volume),64<<10){t.Fatal("tree write",e)};if e=fh.Close();e!=nil{t.Fatal(e)};tree,e:=tr.Commit();if e!=nil{t.Fatal(e)};if e=tr.Close();e!=nil{t.Fatal(e)};roots=append(roots,archiveRoot{Kind:"tree",ID:tree.Tree,Generation:tree.Gen})
  var gold [32]byte;first:=true
  for round:=0;round<1;round++{for j:=0;j<2;j++{arm:=(round+j)%2;h,bh:=newArchivePinned(),newArchivePinned();runtime.GC();var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0);cpu,start:=cpu607(),time.Now()
    p,e:=planArchive(s,nil,roots,false,archGzip,1,h,bh,nil);wall,cpu:=time.Since(start),cpu607()-cpu;runtime.ReadMemStats(&m1);if e!=nil{h.close();bh.close();t.Fatal(e)}
    head,e:=json.Marshal(p.hdr);if e!=nil{t.Fatal(e)};sum:=sha256.New();sum.Write(head);sum.Write(p.recordList());for _,b:=range p.catalog.finish(){sum.Write(b.data)};for _,b:=range p.records.finish(){sum.Write(b.data)}
    var sha [32]byte;copy(sha[:],sum.Sum(nil));if first{gold=sha;first=false}else if sha!=gold{t.Fatal("exact plan/coded metadata differs")}
    t.Logf("plan n=%d round=%d arm=%d groups_retained=%d records=%d allocation=%d allocs=%d cpu=%s wall=%s exact_sha=%x",n,round,arm,len(p.groups),len(p.data),m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,cpu,wall,sha)
    h.close();bh.close()
  }}
  var archiveHash [32]byte
  for arm:=0;arm<2;arm++{path:=filepath.Join(t.TempDir(),fmt.Sprintf("arm%d.tar",arm));f,e:=os.Create(path);if e!=nil{t.Fatal(e)};info,e:=writeArchive(s,nil,roots,f,archiveOptions{codec:archGzip,workers:1});if e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
   f,e=os.Open(path);if e!=nil{t.Fatal(e)};h:=sha256.New();if _,e=io.Copy(h,f);e!=nil{t.Fatal(e)};f.Close();var sh [32]byte;copy(sh[:],h.Sum(nil));if arm==0{archiveHash=sh}else if archiveHash!=sh{t.Fatal("native exact archive file changed")}
   vr,e:=verifyArchives([]string{path});if e!=nil||len(vr)!=1||vr[0].ID!=info.ID{t.Fatal("native independent archive verify",e)}
   t.Logf("archive n=%d arm=%d native_id=%s sha=%x bytes=%d",n,arm,info.ID,sh,info.ArchiveBytes)
  };
  vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("native store deep",e,vr.Issues)}
 })}
}

// Compare the actual old member writer and production bounded writer, including
// TAR header, exact record bytes, index and archive ID. Serialization-only
// vectors are not claimed to be million-object store archives.
func TestBacklogArchiveRecordMember607(t *testing.T){
 for _,n:=range []int{0,1,1023,1024,1025,250000,1000000}{
  p:=&archivePlanner{data:make([]archiveRec,n)}
  var key [8]byte;for i:=range p.data{binary.LittleEndian.PutUint64(key[:],uint64(i));p.data[i]=archiveRec{sum:sha256.Sum256(key[:]),n:uint32(1024+i%4096),kind:archChunk}}
  if n>0{p.meta=[]archiveRec{{sum:sha256.Sum256([]byte("manifest")),n:100,kind:archManifest}};p.ext=[]archiveRec{{sum:sha256.Sum256([]byte("external")),n:5000,kind:archChunk,base:1}}}
  var goldID,goldSHA [32]byte;var goldBytes int64
  for round:=0;round<3;round++{for j:=0;j<2;j++{arm:=(round+j)%2;runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);cpu,start:=cpu607(),time.Now();h:=sha256.New();aw:=newArchiveWriter(h)
   if arm==0{raw:=p.recordList();n:=int64(len(raw));if e:=aw.member(archiveRow{typ:archMemberRecords,stored:n,raw:n,sha:sha256.Sum256(raw)},raw);e!=nil{t.Fatal(e)}}else if e:=aw.putRecords(p);e!=nil{t.Fatal(e)}
   id,e:=aw.finish();if e!=nil{t.Fatal(e)};var digest [32]byte;copy(digest[:],h.Sum(nil));runtime.ReadMemStats(&b)
   if round==0&&j==0{goldID,goldSHA,goldBytes=id,digest,aw.cw.n}else if id!=goldID||digest!=goldSHA||aw.cw.n!=goldBytes{t.Fatal("exact old/new member encoding or index")}
   t.Logf("record_member n=%d arm=%d round=%d bytes=%d alloc=%d allocs=%d cpu=%s wall=%s sha=%x",n,arm,round,aw.cw.n,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,cpu607()-cpu,time.Since(start),digest)
  }}
 }
}
