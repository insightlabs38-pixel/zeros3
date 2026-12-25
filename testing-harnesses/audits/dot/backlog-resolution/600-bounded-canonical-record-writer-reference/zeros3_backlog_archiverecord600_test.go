package main
import("archive/tar";"encoding/binary";"bytes";"compress/gzip";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"runtime";"syscall";"testing";"time")
var archiveRecordStream600 bool
func cpu600()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func source600(t *testing.T,version string,n int)[][]byte{
 f,e:=os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_600_TS"),version+".tgz"));if e!=nil{t.Fatal(e)};defer f.Close();g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer g.Close();r:=tar.NewReader(g)
 out:=make([][]byte,0,n)
 for len(out)<n{h,e:=r.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA{continue}
  for h.Size>0&&len(out)<n{size:=min(int64(1024),h.Size);b:=make([]byte,size);if _,e=io.ReadFull(r,b);e!=nil{t.Fatal(e)};h.Size-=size;if size>=256{out=append(out,b)}}
 }
 if len(out)!=n{t.Fatal("not enough real source pieces",len(out),n)};return out
}
func TestBacklogArchiveRecords600(t *testing.T){
 for _,n:=range []int{2048,8192}{t.Run(fmt.Sprint(n),func(t *testing.T){
  originals:=source600(t,"4.3.3",n);changed:=source600(t,"4.0.8",n/8)
  s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
  var roots []archiveRoot
  for round,bodies:=range [][][]byte{originals,changed}{for i,b:=range bodies{var meta map[string]string;if i%2==0{meta=map[string]string{"source":"TypeScript","source-release":[]string{"4.3.3","4.0.8"}[round],"piece-index":fmt.Sprint(i),"class":"controlled-metadata"}};done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(b),true,ingestOptions{size:int64(len(b)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",fmt.Sprintf("src/piece-%06d",i),ing,"application/octet-stream",meta,putCondition{})};done();if e!=nil{t.Fatal(e)}}
   v:="3.9.10";if round==1{v="4.0.8"}
   large,e:=os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_600_TS"),v+".tgz"));if e!=nil{t.Fatal(e)}
   done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(large),true,ingestOptions{size:int64(len(large)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b","src/large-complete-package.tgz",ing,"application/gzip",nil,putCondition{})};done();if e!=nil{t.Fatal(e)}
   entries,e:=s.captureSnapshotEntries("b","src");if e!=nil||len(entries)!=n+1{t.Fatal("capture",e,len(entries))};d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b",SourcePrefix:"src",Entries:entries}
   if e=s.publishSnapshot(d);e!=nil{t.Fatal(e)};roots=append(roots,archiveRoot{Kind:"snapshot",ID:d.SnapshotID});t.Logf("actual_snapshot round=%d entries=%d",round,len(entries))
  }
  var volume []byte;for _,b:=range originals[:min(1024,n)]{volume=append(volume,b...)};volume=volume[:len(volume)/4096*4096];v,e:=s.VolumeImport(bytes.NewReader(volume),int64(len(volume)),VolumeGeometry{});if e!=nil{t.Fatal("volume",e)};roots=append(roots,archiveRoot{Kind:"volume",ID:v.Volume,Generation:v.Gen})
  tr,e:=s.fileTreeNew();if e!=nil{t.Fatal(e)};fh,e:=tr.OpenFile("real.bin",os.O_CREATE|os.O_RDWR,0o644);if e!=nil{t.Fatal(e)};if k,e:=fh.WriteAt(volume[:min(len(volume),64<<10)],0);e!=nil||k!=min(len(volume),64<<10){t.Fatal("tree write",e)};if e=fh.Close();e!=nil{t.Fatal(e)};tree,e:=tr.Commit();if e!=nil{t.Fatal(e)};if e=tr.Close();e!=nil{t.Fatal(e)};roots=append(roots,archiveRoot{Kind:"tree",ID:tree.Tree,Generation:tree.Gen})
  var gold [32]byte;first:=true
  for round:=0;round<1;round++{for j:=0;j<2;j++{arm:=(round+j)%2;archiveRecordStream600=arm==1;h,bh:=newArchivePinned(),newArchivePinned();runtime.GC();var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0);cpu,start:=cpu600(),time.Now()
    p,e:=planArchive(s,nil,roots,false,archGzip,1,h,bh,nil);wall,cpu:=time.Since(start),cpu600()-cpu;runtime.ReadMemStats(&m1);if e!=nil{h.close();bh.close();t.Fatal(e)}
    head,e:=json.Marshal(p.hdr);if e!=nil{t.Fatal(e)};sum:=sha256.New();sum.Write(head);sum.Write(p.recordList());for _,b:=range p.catalog.finish(){sum.Write(b.data)};for _,b:=range p.records.finish(){sum.Write(b.data)}
    var sha [32]byte;copy(sha[:],sum.Sum(nil));if first{gold=sha;first=false}else if sha!=gold{t.Fatal("exact plan/coded metadata differs")}
    t.Logf("plan n=%d round=%d arm=%d groups_retained=%d records=%d allocation=%d allocs=%d cpu=%s wall=%s exact_sha=%x",n,round,arm,len(p.groups),len(p.data),m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,cpu,wall,sha)
    h.close();bh.close()
  }}
  var archiveHash [32]byte
  for arm:=0;arm<2;arm++{archiveRecordStream600=arm==1;path:=filepath.Join(t.TempDir(),fmt.Sprintf("arm%d.tar",arm));f,e:=os.Create(path);if e!=nil{t.Fatal(e)};runtime.GC();var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0);cpu,start:=cpu600(),time.Now();info,e:=writeArchive(s,nil,roots,f,archiveOptions{codec:archGzip,workers:1});runtime.ReadMemStats(&m1);t.Logf("write n=%d arm=%d allocation=%d allocs=%d cpu=%s wall=%s",n,arm,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,cpu600()-cpu,time.Since(start));if e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
   f,e=os.Open(path);if e!=nil{t.Fatal(e)};h:=sha256.New();if _,e=io.Copy(h,f);e!=nil{t.Fatal(e)};f.Close();var sh [32]byte;copy(sh[:],h.Sum(nil));if arm==0{archiveHash=sh}else if archiveHash!=sh{t.Fatal("native exact archive file changed")}
   vr,e:=verifyArchives([]string{path});if e!=nil||len(vr)!=1||vr[0].ID!=info.ID{t.Fatal("native independent archive verify",e)}
   t.Logf("archive n=%d arm=%d native_id=%s sha=%x bytes=%d",n,arm,info.ID,sh,info.ArchiveBytes)
  };archiveRecordStream600=false
  vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("native store deep",e,vr.Issues)}
 })}
}

// The immutable plan is traversed twice. First pass computes exactly the same member digest;
// second emits exactly the same canonical bytes. No archive or source validation is changed.
func recordListTo600(p *archivePlanner,w io.Writer)error{
 const rows=1024
 buf:=make([]byte,0,archiveRecSize*rows)
 flush:=func()error{if len(buf)==0{return nil};n,e:=w.Write(buf);if e==nil&&n!=len(buf){e=io.ErrShortWrite};buf=buf[:0];return e}
 for _,list:=range [][]archiveRec{p.data,p.meta,p.ext}{
  for _,r:=range list{
   buf=binary.BigEndian.AppendUint32(append(buf,r.sum[:]...),r.n)
   buf=append(buf,r.kind,r.base,0,0)
   if len(buf)==cap(buf){if e:=flush();e!=nil{return e}}
  }
 }
 return flush()
}
func streamArchiveRecords600(aw *archiveWriter,p *archivePlanner)error{
 n:=int64(archiveRecSize)*(int64(len(p.data))+int64(len(p.meta))+int64(len(p.ext)))
 h:=sha256.New();if e:=recordListTo600(p,h);e!=nil{return e}
 var sum [32]byte;copy(sum[:],h.Sum(nil))
 r:=archiveRow{typ:archMemberRecords,stored:n,raw:n,sha:sum}
 aw.count[archMemberRecords]++
 if e:=aw.tw.WriteHeader(&tar.Header{Typeflag:tar.TypeReg,Name:archivePrefix+"records.bin",Mode:0444,Size:n,ModTime:time.Unix(0,0),Format:tar.FormatUSTAR});e!=nil{return e}
 r.off=aw.cw.n
 if e:=recordListTo600(p,aw.tw);e!=nil{return e}
 aw.index=r.append(aw.index);return nil
}
// Controlled serialization-only vectors: no claim of million-object native workload.
func TestBacklogRecordVector600(t *testing.T){
 for _,n:=range []int{250000,1000000}{
  p:=&archivePlanner{data:make([]archiveRec,n)}
  var key [8]byte;for i:=range p.data{binary.LittleEndian.PutUint64(key[:],uint64(i));p.data[i]=archiveRec{sum:sha256.Sum256(key[:]),n:uint32(1024+i%4096),kind:archChunk}}
  var gold [32]byte
  for round:=0;round<3;round++{for j:=0;j<2;j++{arm:=(round+j)%2;runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);cpu,start:=cpu600(),time.Now();var digest [32]byte
   if arm==0{raw:=p.recordList();digest=sha256.Sum256(raw);k,e:=io.Discard.Write(raw);if e!=nil||k!=n*archiveRecSize{t.Fatal("stock output")}}else{h:=sha256.New();if e:=recordListTo600(p,h);e!=nil{t.Fatal(e)};copy(digest[:],h.Sum(nil));if e:=recordListTo600(p,io.Discard);e!=nil{t.Fatal(e)}}
   runtime.ReadMemStats(&b);if round==0&&j==0{gold=digest}else if digest!=gold{t.Fatal("record vector exact digest")}
   t.Logf("vector n=%d arm=%d round=%d bytes=%d allocation=%d allocs=%d cpu=%s wall=%s sha=%x",n,arm,round,n*archiveRecSize,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,cpu600()-cpu,time.Since(start),digest)
  }}
 }
}
