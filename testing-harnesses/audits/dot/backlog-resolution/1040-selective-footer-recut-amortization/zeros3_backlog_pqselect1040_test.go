package main
import (
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "slices"
 "testing"
 "time"
)
func read1040(t *testing.T,s *Store,k string,expected []byte) manifestV1{
 t.Helper();e,m,err:=s.HeadObject("b",k);if err!=nil||e.size!=int64(len(expected)){t.Fatal("head",err)}
 r:=s.openObjectReader(m,byteRange{start:0,end:e.size-1});defer r.close();got:=[]byte{}
 for{d,err:=r.next();if err==io.EOF{break};if err!=nil{t.Fatal(err)};got=append(got,d...)}
 if !bytes.Equal(got,expected)||m.ObjectSHA256!=fmt.Sprintf("%x",sha256.Sum256(expected)){t.Fatal("native object proof")}
 return m
}
func count1040(ms []manifestV1)(int,int64){d:=map[string]int64{};for _,m:=range ms{for _,c:=range m.Chunks{d[c.SHA256]=c.Length}};var n int64;for _,x:=range d{n+=x};return len(d),n}
func TestBacklogPQSelect1040(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1040_ROOT")
 fixtures:=[]string{"pq103-acquisition/fixtures/plain-lz4.parquet","pq103-acquisition/fixtures/large-lz4.parquet","pq103-acquisition/fixtures/snappy.parquet","pq245-study/fixtures/wide-1024-nostats.parquet","pq245-study/fixtures/wide-256-stats.parquet","pqfooter1038-study/pa_index.parquet"}
 for _,name:=range fixtures{t.Run(filepath.Base(name),func(t *testing.T){
  b,err:=os.ReadFile(filepath.Join(root,name));if err!=nil{t.Fatal(err)}
  length:=int64(len(b));pf,err:=repPQOpen(bytes.NewReader(b),length,repPQLimits{});if err!=nil{t.Fatal(err)}
  zero:=0;starts:=map[int64]bool{};nodict,ncols:=0,0
  for _,rg:=range pf.RowGroups{for _,x:=range rg.Chunks{if x.Start<0||x.End<x.Start||x.End>length{t.Fatal("footer span")};ncols++;if x.DictOff<0{nodict++};starts[x.Start]=true}}
  
  tops:=[]string{};for _,c:=range pf.Columns{if !slices.Contains(tops,c.Path[0]){tops=append(tops,c.Path[0])}}
  type job struct{cols []string; groups []int};sels:=[]job{{[]string{tops[0]},nil},{[]string{tops[len(tops)-1]},nil}}
  alt:=[]string{};for i,c:=range tops{if i%2==0{alt=append(alt,c)}};sels=append(sels,job{alt,nil});for j:=range min(8,len(pf.RowGroups)+len(tops)){sels=append(sels,job{[]string{tops[(j*7919)%len(tops)]},[]int{j%len(pf.RowGroups)}})};sels=append(sels,job{nil,[]int{len(pf.RowGroups)-1}})
  for _,mode:=range []string{"ordinary","select-4k","select-16k"}{t.Run(mode,func(t *testing.T){
   s,err:=OpenStore(t.TempDir());if err!=nil{t.Fatal(err)};defer func(){s.Close()}();s.setRepMode(repModeOff);if err=s.CreateBucket("b");err!=nil{t.Fatal(err)}
   st:=time.Now();ing,err:=s.ingestStream(bytes.NewReader(b),true,ingestOptions{size:length,overlapFlush:true});if err!=nil{t.Fatal(err)}
   _,err=s.commitIngested("b","source",ing,"application/vnd.apache.parquet",nil,putCondition{});if err!=nil{t.Fatal(err)};put:=time.Since(st)
   initial:=read1040(t,s,"source",b);has:=map[int64]bool{};at:=int64(0);for _,c:=range initial.Chunks{has[at]=true;at+=c.Length}
   missed:=0;for k:=range starts{if !has[k]{missed++}}
   var recut time.Duration;var reused int64;eligible:=0;recutDone:=false
   threshold:=int64(composeCutMin);if mode=="select-16k"{threshold=16<<10}
   ends:=[]int64{0,length};elig:=map[int64]bool{}
   for _,rg:=range pf.RowGroups{for _,x:=range rg.Chunks{if x.End-x.Start>=threshold{elig[x.Start]=true;elig[x.End]=true;ends=append(ends,x.Start,x.End)}}}
   for k:=range elig{if k!=length&&!has[k]{eligible++}}
   slices.Sort(ends);ends=slices.Compact(ends)
   var ranges []ComposeRange;for i:=range len(ends)-1{n:=ends[i+1]-ends[i];ranges=append(ranges,ComposeRange{Source:&zero,Offset:ends[i],Length:&n})}
   if mode!="ordinary"&&eligible>0{recutDone=true;st=time.Now();res,e:=s.Compose(context.Background(),ComposeRequest{Version:2,Bucket:"b",Key:"source",Sources:[]ComposeSource{{Bucket:"b",Key:"source"}},Ranges:ranges,Size:&length,SHA256:fmt.Sprintf("%x",sha256.Sum256(b)),ContentType:"application/vnd.apache.parquet",CutAtRanges:true});if e!=nil{t.Fatal(e)};recut=time.Since(st);reused=res.Reused}
   src:=read1040(t,s,"source",b);has=map[int64]bool{};at=0;for _,c:=range src.Chunks{has[at]=true;at+=c.Length};after:=0;for k:=range starts{if !has[k]{after++}}
   ms:=[]manifestV1{initial,src};_,prev:=count1040(ms);viewBytes,viewNew,viewReused:=int64(0),int64(0),int64(0);var viewTime time.Duration;var bodies [][]byte
   seenJobs:=map[string]bool{};for _,job:=range sels{jk:=fmt.Sprint(job.cols,job.groups);if seenJobs[jk]{continue};seenJobs[jk]=true;i:=len(bodies);cols:=job.cols;
    read:=func(off,n int64)([]byte,error){if off<0||n<0||off>length-n{return nil,fmt.Errorf("owned range")};return b[off:off+n],nil}
    rs,n,e:=pqProject(length,read,cols,job.groups);if e!=nil{t.Fatal(e)}
    var want []byte;for _,r:=range rs{if r.Source!=nil{l:=length-r.Offset;if r.Length!=nil{l=*r.Length};want=append(want,b[r.Offset:r.Offset+l]...)}else if r.Zeros>0{want=append(want,make([]byte,r.Zeros)...)}else{want=append(want,r.Data...)}}
    if n!=int64(len(want)){t.Fatal("projected recipe size")};if _,e=repPQOpen(bytes.NewReader(want),n,repPQLimits{});e!=nil{t.Fatal("projected native metadata",e)}
    key:=fmt.Sprintf("view-%d",i);st=time.Now();res,e:=s.Compose(context.Background(),ComposeRequest{Version:2,Bucket:"b",Key:key,Sources:[]ComposeSource{{Bucket:"b",Key:"source"}},Ranges:rs,Size:&n,SHA256:fmt.Sprintf("%x",sha256.Sum256(want)),ContentType:"application/vnd.apache.parquet",CutAtRanges:true});viewTime+=time.Since(st);if e!=nil{t.Fatal(e)}
    vm:=read1040(t,s,key,want);ms=append(ms,vm);viewBytes+=n;viewReused+=res.Reused;bodies=append(bodies,want);_,cur:=count1040(ms);viewNew+=cur-prev;prev=cur
   }
   unique,un:=count1040(ms);vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("deep",e,vr.Issues)}
   dir:=s.root;if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(dir);if e!=nil{t.Fatal(e)};read1040(t,s,"source",b);for i,x:=range bodies{read1040(t,s,fmt.Sprintf("view-%d",i),x)};vr,e=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("deep reopen",e,vr.Issues)}
   t.Logf("pqfooter1040 fixture=%s mode=%s source=%d groups=%d columns=%d nodict=%d missed_before=%d missed_after=%d original_records=%d final_records=%d recut_reused=%d eligible_missing=%d recut_done=%t views=%d view_bytes=%d view_reused=%d view_new=%d union_records=%d union_logical=%d put_ns=%d recut_ns=%d views_ns=%d",name,mode,length,len(pf.RowGroups),ncols,nodict,missed,after,len(initial.Chunks),len(src.Chunks),reused,eligible,recutDone,len(bodies),viewBytes,viewReused,viewNew,unique,un,put.Nanoseconds(),recut.Nanoseconds(),viewTime.Nanoseconds())
  })}
 })}
}
