package main
import("crypto/sha256";"encoding/binary";"fmt";"hash/crc32";"os";"path/filepath";"reflect";"runtime";"testing";"time")
func TestBacklogJournalGroupGrowth3709(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 root:=t.TempDir();s,e:=OpenStore(root);must(e);must(s.CreateBucket("actual"))
 src,e:=os.ReadFile("/tmp/zs-base235/zeros3.go");must(e)
 for i:=0;i<128;i++{_,e=s.PutObject("actual",fmt.Sprintf("obj-%03d",i),src[i*4096:(i+1)*4096],"application/octet-stream",nil);must(e)}
 must(s.Close());path:=filepath.Join(root,"journal","visibility.log");f,e:=os.Open(path);must(e);st,e:=f.Stat();must(e);id,pos,e:=journalGroupHeader(f);must(e);_ = pos
 var originals []journalRecord
 sc,_,ae,e:=scanJournalGroups(f,0,st.Size(),0,true,func(r journalRecord)error{originals=append(originals,r);return nil});must(e);must(ae);if sc.Damage!=nil||len(originals)<128{t.Fatal("actual grouped journal",len(originals),sc.Damage)}
 must(f.Close())
 // Construct separate sealed scan fixtures by resampling exact native payloads;
 // this is not an application-state replay of duplicated operations.
 mk:=func(name string,counts []int)string{
  p:=filepath.Join(t.TempDir(),name);out,e:=os.Create(p);must(e);head:=journalGroupFileHeader(id);_,e=out.Write(head);must(e)
  pos:=journalGroupPos{end:journalGroupFile,digest:sha256.Sum256(head)};at:=0
  for _,count:=range counts{
   b:=make([]byte,journalGroupBegin)
   for j:=0;j<count;j++{
    r:=originals[at%len(originals)];at++
    start:=len(b);var h [journalHeaderSize]byte;copy(h[:4],journalMagic);binary.BigEndian.PutUint16(h[4:6],journalFrameVersion);h[6]=r.recType;binary.BigEndian.PutUint64(h[8:16],pos.sequence+uint64(j)+1);binary.BigEndian.PutUint32(h[16:20],uint32(len(r.payload)));b=append(b,h[:]...);b=append(b,r.payload...);b=binary.BigEndian.AppendUint32(b,crc32.Checksum(b[start:],castagnoliTable))
   }
   g,next:=journalSealGroup(b,pos,count);pos=next;_,e=out.Write(g);must(e)
  };must(out.Sync());must(out.Close());return p
 }
 increasing:=make([]int,128);stable:=make([]int,128);for i:=range increasing{increasing[i]=2*i+1;stable[i]=128}
 for _,item:=range []struct{name,path string}{{"actual",path},{"growth",mk("growth",increasing)},{"stable",mk("stable",stable)}}{
  f,e:=os.Open(item.path);must(e);st,e:=f.Stat();must(e)
  stockCap,growCap,stockTotal,growTotal,groups:=0,0,int64(0),int64(0),0
  for at:=int64(journalGroupFile);at<st.Size();{
   var h [journalGroupBegin]byte;_,e:=f.ReadAt(h[:],at);must(e);size:=int(binary.BigEndian.Uint32(h[4:]));if size<journalGroupBegin+journalGroupFooter||size>maxJournalGroup||int64(size)>st.Size()-at{t.Fatal("fixture geometry")}
   if size>stockCap{stockCap=size;stockTotal+=int64(stockCap)}
   if size>growCap{growCap=max(size,min(maxJournalGroup,growCap+growCap/2));growTotal+=int64(growCap)}
   groups++;at+=int64(size)
  }
  t.Logf("actual %s groups=%d requested buffer totals exact/geometric=%d/%d retained=%d/%d",item.name,groups,stockTotal,growTotal,stockCap,growCap)
  type result struct{Scan journalScan;Pos journalGroupPos;Digest [32]byte;Records int;Alloc uint64;Time time.Duration}
  run:=func(grow bool,keep bool)(r result){
   runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now();h:=sha256.New()
   callback:=func(row journalRecord)error{var p [17]byte;binary.LittleEndian.PutUint64(p[:8],row.seq);p[8]=row.recType;binary.LittleEndian.PutUint64(p[9:],uint64(len(row.payload)));h.Write(p[:]);h.Write(row.payload);r.Records++;return nil}
   var ae,e error
   if grow{r.Scan,r.Pos,ae,e=scanJournalGroupsGrow3709(f,0,st.Size(),0,keep,callback)}else{r.Scan,r.Pos,ae,e=scanJournalGroups(f,0,st.Size(),0,keep,callback)}
   must(e);must(ae);if r.Scan.Damage!=nil{t.Fatal(r.Scan.Damage)};h.Sum(r.Digest[:0]);r.Time=time.Since(start);runtime.ReadMemStats(&b);r.Alloc=b.TotalAlloc-a.TotalAlloc;return
  }
  for _,keep:=range []bool{false,true}{a,b:=run(false,keep),run(true,keep);if !reflect.DeepEqual(a.Scan,b.Scan)||a.Pos!=b.Pos||a.Digest!=b.Digest||a.Records!=b.Records{t.Fatal("scan exact",item.name,keep)}
   t.Logf("native %s bytes=%d records=%d keep=%t alloc=%d/%d wall=%s/%s exact",item.name,st.Size(),a.Records,keep,a.Alloc,b.Alloc,a.Time,b.Time)}
  must(f.Close())
 }
}
