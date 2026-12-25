package main
import(
 "archive/tar"
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "sort"
 "testing"
 "time"
)
func source1044(t *testing.T,version string,choose map[string]bool)map[string][]byte{
 f,e:=os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_1044_TS"),version+".tgz"));if e!=nil{t.Fatal(e)};defer f.Close()
 z,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer z.Close();r:=tar.NewReader(z);out:=map[string][]byte{}
 for{h,e:=r.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA{continue};if h.Size>128<<10||h.Size<4096||choose!=nil&&!choose[h.Name]{continue};b,e:=io.ReadAll(r);if e!=nil||int64(len(b))!=h.Size{t.Fatal("source entry",e)};out[h.Name]=b}
 return out
}
func TestBacklogCartridge1044(t *testing.T){
 versions:=[]string{"2.0.9","2.0.10","2.1.4","3.9.10","4.0.8","4.3.3"}
 first:=source1044(t,versions[0],nil);names:=[]string{};for k:=range first{names=append(names,k)};sort.Strings(names);if len(names)<12{t.Fatal("actual eligible files",len(names))}
 choose:=map[string]bool{};for _,k:=range names[:min(24,len(names))]{choose[k]=true}
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 originals:=[]map[string][]byte{};var roots []archiveRoot;previous:=map[string][]byte{}
 for j,v:=range versions{
  src:=source1044(t,v,choose);if len(src)==0{t.Fatal("retained path fixture empty",v)}
  for k,b:=range src{if old,ok:=previous[k];ok&&bytes.Equal(old,b){continue}
   done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(b),true,ingestOptions{size:int64(len(b)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",k,ing,"application/octet-stream",nil,putCondition{})};done();if e!=nil{t.Fatal(e)}
  }
  for k:=range previous{if _,ok:=src[k];!ok{if e=s.DeleteObject("b",k);e!=nil{t.Fatal(e)}}}
  previous=src;originals=append(originals,src)
  entries,e:=s.captureSnapshotEntries("b","");if e!=nil||len(entries)!=len(src){t.Fatal("source snapshot",e,len(entries),len(src))}
  d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:entries}
  if e=s.publishSnapshot(d);e!=nil{t.Fatal(e)};roots=append(roots,archiveRoot{Kind:"snapshot",ID:d.SnapshotID})
  t.Logf("cartridge1044 source_epoch=%d version=%s files=%d",j,v,len(src))
 }
 for _,mode:=range []string{"full","diff2","diff3","group2","group3"}{t.Run(mode,func(t *testing.T){
  dir:=t.TempDir();var all []string;var paths=make([][]string,len(roots));delay:=make([]int,len(roots));sizes:=map[string]int64{};var encoded time.Duration
  write:=func(name string,rs []archiveRoot,base []string)string{
   path:=filepath.Join(dir,name);f,e:=os.Create(path);if e!=nil{t.Fatal(e)}
   var bases *Store;if len(base)>0{bases,e=openBundles(base,false);if e!=nil{t.Fatal(e)};defer closeBundles(bases)}
   at:=time.Now();st,e:=writeArchive(s,bases,rs,f,archiveOptions{codec:archGzip,workers:1});encoded+=time.Since(at);if e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
   fi,e:=os.Stat(path);if e!=nil||fi.Size()!=st.ArchiveBytes{t.Fatal("actual archived size",e)}
   sizes[path]=fi.Size();all=append(all,path);t.Logf("cartridge1044 file mode=%s name=%s roots=%d external=%d records=%d bytes=%d",mode,name,len(rs),st.External,st.Records,st.ArchiveBytes);return path
  }
  switch mode{
  case "full":for i,r:=range roots{paths[i]=[]string{write(fmt.Sprintf("full-%d.tar",i),[]archiveRoot{r},nil)}}
  case "diff2","diff3":
   span:=2;if mode=="diff3"{span=3};var base []string
   for i,r:=range roots{if i%span==0{base=nil};newpath:=write(fmt.Sprintf("part-%d.tar",i),[]archiveRoot{r},base);base=append(base,newpath);paths[i]=append([]string(nil),base...)}
  case "group2","group3":
   span:=2;if mode=="group3"{span=3};for i:=0;i<len(roots);i+=span{end:=min(i+span,len(roots));p:=write(fmt.Sprintf("group-%d.tar",i),roots[i:end],nil);for j:=i;j<end;j++{paths[j]=[]string{p};delay[j]=end-1-j}}
  }
  var total,restoreBytes int64;maxFiles,maxDelay:=0,0
  for _,x:=range all{total+=sizes[x]}
  for i,rs:=range paths{
   // Actual portable closure only, no access to original store while reading.
   v,e:=verifyArchives(rs);if e!=nil||len(v)!=len(rs){t.Fatal("complete portable verification",e)}
   recovered,e:=openBundles(rs,false);if e!=nil{t.Fatal(e)}
   view,e:=recovered.SnapshotOpenView(roots[i].ID);if e!=nil||len(view.d.Entries)!=len(originals[i]){t.Fatal("snapshot coverage",e)}
   for _,entry:=range view.d.Entries{
    want,ok:=originals[i][entry.Key];if !ok{t.Fatal("unexpected snapshot entry",entry.Key)}
    f,e:=view.open(&entry);if e!=nil||f.Size!=int64(len(want)){t.Fatal("archive-only file",e)}
    got:=make([]byte,f.Size);n,e:=f.ReadAt(got,0);if e!=nil&&e!=io.EOF||n!=len(got)||sha256.Sum256(got)!=sha256.Sum256(want)||!bytes.Equal(got,want){t.Fatal("archive-only file proof",e,n)}
   }
   view.Close();closeBundles(recovered);var bytes int64;for _,p:=range rs{bytes+=sizes[p]};restoreBytes+=bytes;maxFiles=max(maxFiles,len(rs));maxDelay=max(maxDelay,delay[i])
   t.Logf("cartridge1044 restore mode=%s epoch=%d files=%d closure_bytes=%d delay_epochs=%d",mode,i,len(rs),bytes,delay[i])
  }
  t.Logf("cartridge1044 summary mode=%s written=%d cartridges=%d max_restore_files=%d mean_closure_bytes=%d max_delay_epochs=%d encode_ns=%d",mode,total,len(all),maxFiles,restoreBytes/int64(len(roots)),maxDelay,encoded.Nanoseconds())
 })}
 vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("source deep",e,vr.Issues)}
}
