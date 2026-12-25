package main
import("archive/tar";"bytes";"compress/gzip";"crypto/sha256";"encoding/hex";"fmt";"io";"os";"path/filepath";"slices";"strings";"syscall";"testing";"time")
var archiveRelativePrefix605 bool
func cpu605()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
type arch605file struct{name string;body []byte}
func load605(t *testing.T,version string) []arch605file{
 f,e:=os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_605_TS"),version+".tgz"));if e!=nil{t.Fatal(e)};defer f.Close();g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer g.Close()
 r:=tar.NewReader(g);var files []arch605file;var total int64
 for{h,e:=r.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA{continue};if h.Size<256||h.Size>8<<20||total+h.Size>10<<20{continue};if !strings.HasPrefix(h.Name,"package/"){t.Fatal("corpus path")};b,e:=io.ReadAll(r);if e!=nil||int64(len(b))!=h.Size{t.Fatal("source exact",e)};files=append(files,arch605file{strings.TrimPrefix(h.Name,"package/"),b});total+=h.Size}
 if total<2<<20{t.Fatal("inadequate native block scale",version,total)};slices.SortFunc(files,func(a,b arch605file)int{return strings.Compare(a.name,b.name)});t.Logf("source_version=%s files=%d logical=%d",version,len(files),total);return files
}

func TestBacklogNativeArchivePrefix605(t *testing.T){
 for _,mode:=range []string{"new-relocated","new-stable","old-relocated","old-stable"}{t.Run(mode,func(t *testing.T){
  s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
  versions:=[]string{"3.9.10","4.0.8","4.3.3"};if strings.HasPrefix(mode,"old"){versions=[]string{"2.0.9","2.0.10","2.1.4"}}
  type want struct{key,sha string;sums [][32]byte}
  var roots []archiveRoot;expected:=map[string][]want{};frames:=map[string][32]byte{}
  for j,v:=range versions{
   fs:=load605(t,v);prefix:="";if strings.HasSuffix(mode,"relocated"){prefix=fmt.Sprintf("release%d/",j)}
   for _,f:=range fs{done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(f.body),true,ingestOptions{size:int64(len(f.body)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",prefix+f.name,ing,"application/octet-stream",nil,putCondition{})};done();if e!=nil{t.Fatal(e)}}
   entries,e:=s.captureSnapshotEntries("b",strings.TrimSuffix(prefix,"/"));if e!=nil{t.Fatal(e)}
   d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b",SourcePrefix:strings.TrimSuffix(prefix,"/"),Entries:entries}
   if e=s.publishSnapshot(d);e!=nil{t.Fatal(e)};roots=append(roots,archiveRoot{Kind:"snapshot",ID:d.SnapshotID})
   _,frame,e:=s.readSnapshotFrame(d.SnapshotID);if e!=nil{t.Fatal(e)};frames[d.SnapshotID]=sha256.Sum256(frame)
   for _,x:=range entries{sha,e:=decodeHexSHA256(x.ManifestSHA256);if e!=nil{t.Fatal(e)};_,m,e:=s.readBundleManifest(bundleManifestRef{x.ManifestUUID,sha});if e!=nil{t.Fatal(e)};w:=want{key:x.Key,sha:m.ObjectSHA256};for _,c:=range m.Chunks{k,e:=decodeHexSHA256(c.SHA256);if e!=nil{t.Fatal(e)};w.sums=append(w.sums,k)};expected[d.SnapshotID]=append(expected[d.SnapshotID],w)}
  }
  var goldID string;var goldBytes int64
  for _,arm:=range []int{0,1}{t.Run(fmt.Sprint(arm),func(t *testing.T){
   archiveRelativePrefix605=arm==1
   path:=filepath.Join(t.TempDir(),"archive.tar");f,e:=os.Create(path);if e!=nil{t.Fatal(e)}
   start,cpu:=time.Now(),cpu605();st,e:=writeArchive(s,nil,append([]archiveRoot(nil),roots...),f,archiveOptions{codec:archLZMA,workers:1});spent,wall:=cpu605()-cpu,time.Since(start);archiveRelativePrefix605=false;if e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)};if arm==0{goldID,goldBytes=st.ID,st.ArchiveBytes}else if strings.HasSuffix(mode,"stable")&&(st.ID!=goldID||st.ArchiveBytes!=goldBytes){t.Fatal("prefixless stock bytes changed")}
   vr,e:=verifyArchives([]string{path});if e!=nil||len(vr)!=1||vr[0].ID!=st.ID{t.Fatal("native independent verifier",e)}
   f,e=os.Open(path);if e!=nil{t.Fatal(e)};fi,e:=f.Stat();if e!=nil{t.Fatal(e)};a,e:=openArchive(f,fi.Size(),"native");if e!=nil{t.Fatal(e)}
   var costs []int64;for _,list:=range expected{for _,v:=range list{seen:=map[int]bool{};var cost int64;for _,sum:=range v.sums{n,ok:=a.find(&sum);if !ok{t.Fatal("missing logical record")};j:=a.blockOf(n);if !seen[j]{cost+=a.blocks[j].raw;seen[j]=true}};costs=append(costs,cost)}}
   slices.Sort(costs);f.Close()
   // Fully qualified existing format import, then independent source frame and whole object digest checks.
   dest:=t.TempDir();res,e:=importArchiveFiles(dest,[]string{path},nil);if e!=nil||len(res.Imported)!=len(roots){t.Fatal("native import",e,res.Imported)}
   dst,e:=OpenStore(dest);if e!=nil{t.Fatal(e)};defer dst.Close()
   buf:=make([]byte,64<<10);count:=0
   for id,list:=range expected{_,frame,e:=dst.readSnapshotFrame(id);if e!=nil||sha256.Sum256(frame)!=frames[id]{t.Fatal("exact imported native root frame",id,e)};view,e:=dst.SnapshotOpenView(id);if e!=nil{t.Fatal(e)};for i,v:=range list{if view.d.Entries[i].Key!=v.key{t.Fatal("exact imported entry order")};sf,e:=view.open(&view.d.Entries[i]);if e!=nil{t.Fatal(e)};h:=sha256.New();for off:=int64(0);off<sf.Size;{k:=int(min(int64(len(buf)),sf.Size-off));n,e:=sf.ReadAt(buf[:k],off);if (e!=nil&&e!=io.EOF)||n!=k{t.Fatal("imported read",e,n)};h.Write(buf[:k]);off+=int64(k)};if hex.EncodeToString(h.Sum(nil))!=v.sha{t.Fatal("imported original whole SHA",id,v.key)};count++};view.Close()}
   deep,e:=dst.Verify(true);if e!=nil||!deep.OK(){t.Fatal("native deep of imported archive",e,deep.Issues)}
   t.Logf("mode=%s arm=%d native_total=%d content=%d other=%d roots=%d files=%d cold_p95_decoded=%d cpu=%s wall=%s archive_id=%s",mode,arm,st.ArchiveBytes,st.StoredContent,st.StoredOther,len(roots),count,costs[len(costs)*95/100],spent,wall,st.ID)
  })}
  archiveRelativePrefix605=false;deep,e:=s.Verify(true);if e!=nil||!deep.OK(){t.Fatal("native source deep",e,deep.Issues)}
 })}
}
