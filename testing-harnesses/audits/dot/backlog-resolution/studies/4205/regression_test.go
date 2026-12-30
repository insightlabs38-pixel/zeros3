package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"syscall";"testing";"time";"math/rand")
func TestBacklogNativeFASTAHistoryGrouping4205(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var cohorts []struct{Name string;Variants []struct{Name,File,SHA string;Bytes int64;Records int}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4205/out/fixture-manifest.json");must(e);must(json.Unmarshal(b,&cohorts));if len(cohorts)!=2{t.Fatal("actual cohorts")}
 alloc:=func(dir string)int64{var n int64;must(filepath.Walk(dir,func(_ string,f os.FileInfo,e error)error{if e!=nil{return e};if x,ok:=f.Sys().(*syscall.Stat_t);ok{n+=x.Blocks*512};return nil}));return n}
 ilim:=FASTAFileImportLimits{FileBytes:64<<20,TotalFileBytes:64<<20,RecordBytes:4<<20,TotalEncodedBytes:96<<20,TotalLayoutBytes:32<<20,Files:8,Records:100000,Runs:1<<20,LineBytes:1<<20}
 vlim:=FASTAFileViewLimits{FileBytes:64<<20,LayoutBytes:32<<20,TotalEncodedBytes:96<<20,Records:100000,Runs:1<<20,TotalExceptions:1<<20,Record:FASTARecordViewLimits{RecordBytes:4<<20,EncodedBytes:8<<20,MaxExceptions:1<<20}}
 for _,c:=range cohorts{t.Run(c.Name,func(t *testing.T){
  for _,group:=range []bool{false,true}{
   dir:=t.TempDir();s,e:=OpenStore(dir);must(e);var before int64;var first FASTAFileImportReceipt
   for i,q:=range c.Variants{
    raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4205_FIXTURES"),q.File));must(e);h:=sha256.Sum256(raw);if int64(len(raw))!=q.Bytes||fmt.Sprintf("%x",h)!=q.SHA{t.Fatal("actual variant",q.Name)}
    src:=[]FASTAFileImportSource{{Name:"source",Reader:bytes.NewReader(raw),Size:int64(len(raw)),SHA:h}}
    start:=time.Now();var r FASTAFileImportReceipt
    if group{r,e=s.FileTreeImportExactFASTAGrouped(ctx,src,ilim)}else{r,e=s.FileTreeImportExactFASTA(ctx,src,ilim)};must(e)
    importNS:=time.Since(start).Nanoseconds();if i==0{first=r}
    s.sealSegments();must(s.Close());total:=alloc(dir);s,e=OpenStore(dir);must(e)
    m:=r.Entries[0];start=time.Now();v,e:=s.FileTreeOpenFASTAFile(ctx,r.Root.Tree,r.Root.Gen,m.LayoutPath,r.Root.Commitment(),m.LayoutSHA,m.SourceSHA,m.SourceSize,vlim);must(e);openNS:=time.Since(start).Nanoseconds()
    hh:=sha256.New();n,e:=io.Copy(hh,io.NewSectionReader(v,0,v.Size()));must(e);if n!=int64(len(raw))||!bytes.Equal(hh.Sum(nil),h[:]){t.Fatal("exact full history",q.Name,group)}
    rg:=rand.New(rand.NewSource(4205));for j:=0;j<32;j++{off:=rg.Intn(len(raw));p:=make([]byte,min(4096,len(raw)-off));k,e:=v.ReadAt(p,int64(off));must(e);if k!=len(p)||!bytes.Equal(p,raw[off:off+len(p)]){t.Fatal("selected history")}};must(v.Close())
    t.Logf("actual %s grouped=%t variant=%s records=%d sourceBytes=%d totalAllocated=%d marginalAllocated=%d importNS=%d openNS=%d selected=32",c.Name,group,q.Name,q.Records,len(raw),total,total-before,importNS,openNS);before=total
   }
   m:=first.Entries[0];v,e:=s.FileTreeOpenFASTAFile(ctx,first.Root.Tree,first.Root.Gen,m.LayoutPath,first.Root.Commitment(),m.LayoutSHA,m.SourceSHA,m.SourceSize,vlim);must(e)
   raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4205_FIXTURES"),c.Variants[0].File));must(e);p:=make([]byte,4096);k,e:=v.ReadAt(p,0);must(e);if k!=len(p)||!bytes.Equal(p,raw[:len(p)]){t.Fatal("older root")}
   must(v.Close());z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)};must(s.Close())
  }
 })}
}
