package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)

func TestBacklogCacheIdle1023(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1023_ROOT")
 files,err:=filepath.Glob(filepath.Join(root,"cacheidle1023-study","corpus","*.a"));if err!=nil||len(files)!=32{t.Fatal("frozen corpus",len(files),err)}
 for _,cohort:=range []string{"dev","hold"} {
  data:=map[[32]byte][]byte{}; var batch []compactCandidate;var input,logical int64
  for _,f:=range files{
   if !strings.HasPrefix(filepath.Base(f),cohort+"-"){continue}
   b,e:=os.ReadFile(f);if e!=nil{t.Fatal(e)};sum:=sha256.Sum256(b);if filepath.Base(f)!=fmt.Sprintf("%s-%x.a",cohort,sum){t.Fatal("cache output identity")}
   input+=int64(len(b));o,at:=buildCut(sum,b,f)
   if o.how!=buildChunks {t.Fatal("expected chunked output")}
   for _,x:=range at{d:=b[x.off:x.off+x.n];if sha256.Sum256(d)!=x.sum{t.Fatal("chunk identity")}
    if data[x.sum]==nil{data[x.sum]=d;logical+=x.n;batch=append(batch,compactCandidate{sum:x.sum,size:x.n})}
   }
  }
  s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)}
  for trial:=0;trial<3;trial++{
   for phase:=0;phase<3;phase++{
    arm:=(trial+phase)%3;var mode string
    var bytesRead,calls atomic.Int64
    read:=func(sum [32]byte)([]byte,error){b:=data[sum];if b==nil{return nil,fmt.Errorf("missing owned input")};bytesRead.Add(int64(len(b)));calls.Add(1);return b,nil}
    skip:=func(c compactCandidate,e error)error{return e}
    comp:=newPackCompressor();var p string;var entries []packEntry
    runtime.GC();var a,z runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now()
    if arm==0{
     mode="wire_deflate"
     b,e:=s.newPackBuilderAs(tierWarm,comp,len(batch),false);if e!=nil{t.Fatal(e)}
     for _,c:=range batch{d,e:=read(c.sum);if e!=nil{t.Fatal(e)};enc,codec:=comp.encodeIndependent(d);b.addEncoded(c.sum,len(d),enc,codec)}
     p,entries,e=b.Finish();if e!=nil{t.Fatal(e)}
    }else{
     mode="independent_recode";comp.noRef=true
     if arm==2{mode="native_ref";comp.noRef=false}
     p,entries,e=s.stagePack(tierWarm,batch,read,skip,comp);if e!=nil{t.Fatal(e)}
    }
    elapsed:=time.Since(st);runtime.ReadMemStats(&z);fi,e:=os.Stat(p);if e!=nil{t.Fatal(e)}
    counts:=map[byte]int{};seen:=map[[32]byte]bool{};support:=int64(0)
    st=time.Now();_,verified,e:=verifyPackFileWhile(p,func(ent packEntry,body,stored []byte)bool{
     counts[ent.codec]++
     if orig:=data[ent.sha];orig!=nil{if seen[ent.sha]||!bytes.Equal(orig,body)||sha256.Sum256(body)!=ent.sha{t.Error("native exact record mismatch");return false};seen[ent.sha]=true}else{support+=int64(ent.stored)}
     return true
    });verify:=time.Since(st)
    if e!=nil||len(seen)!=len(batch)||len(verified)!=len(entries){t.Fatal("complete actual pack verification",e,len(seen),len(batch),len(verified),len(entries))}
    t.Logf("cacheidle1023 cohort=%s trial=%d mode=%s source=%d logical=%d unique=%d pack_bytes=%d support_payload=%d codec_counts=%v stage_ns=%d verify_ns=%d stage_alloc=%d source_reads=%d source_read_bytes=%d",cohort,trial,mode,input,logical,len(batch),fi.Size(),support,counts,elapsed.Nanoseconds(),verify.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,calls.Load(),bytesRead.Load())
    if e=os.Remove(p);e!=nil{t.Fatal(e)}
   }
  }
  if e=s.Close();e!=nil{t.Fatal(e)}
 }
}
