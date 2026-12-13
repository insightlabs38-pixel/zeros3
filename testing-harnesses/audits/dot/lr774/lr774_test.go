package main

import (
 "crypto/md5"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "io"
 "testing"
 "time"
)

type lr774Cost struct{ bytes int; ns int64 }
func lr774Commit(s *Store,proof lr772Verified,doc []byte)(lr774Cost,error){
 var cost lr774Cost
 sum:=sha256.Sum256(doc)
 if _,e:=s.casWriteSum(sum,doc);e!=nil{return cost,e}
 tag:=md5.Sum(doc)
 man:=buildManifestV1FromRefs([]chunkRef{{SHA256:hex.EncodeToString(sum[:]),Length:int64(len(doc))}},int64(len(doc)),sum,hex.EncodeToString(tag[:]),"application/octet-stream",nil)
 intent:=publicationIntent{bucket:proof.bucket,key:proof.key,man:man}
 intent.check=func(_ *objectEntry,exists bool)error{
  if exists{return lr772ErrConflict}
  start:=time.Now()
  end:=lr769Cut(s.journal)
  var src io.ReaderAt=s.journal.f
  if s.journal.log!=nil{src=s.journal.log}
  measured:=&lr769CountReader{ReaderAt:src}
  hits,e:=lr769Read(measured,proof.cut,end,1<<20,proof.bucket,[]string{proof.key})
  cost=lr774Cost{measured.bytes,time.Since(start).Nanoseconds()}
  if e!=nil{return e}
  if hits[proof.key]{return lr772ErrConflict}
  return nil
 }
 err:=s.submitSerialMutation(func()error{_,e:=s.publishNew(intent,true);return e})
 return cost,err
}
func TestLR774ValidationCostAtCommitLock(t *testing.T){
 for _,profile:=range []string{"ungrouped","j2"}{
  t.Run(profile,func(t *testing.T){
   format:="";if profile=="j2"{format="j2"}
   t.Setenv("ZEROS3_JOURNAL_FORMAT",format)
   s,_:=newBucketStore(t);const b="b"
   root:=lr769Cut(s.journal)
   wrap:=func(k string){
    _,e:=s.PutObject(b,k,[]byte("long-window sibling"),"text/plain",nil);mustOK(t,e)
   }
   for i:=range 768{wrap(fmt.Sprintf("unrelated/%03d",i))}
   for rep:=range 7{for j:=range 4{
    arm:=(rep+j)%4
    k:=fmt.Sprintf("target/%d/%d",rep,arm)
    // All these keys really were absent before the workload.
    p:=lr772Verified{s,root,b,k}
    if arm>=2{v,e:=lr772Proof(s,root,b,k,1<<20);mustOK(t,e);p=v}
    if arm!=3{wrap(fmt.Sprintf("tail/%02d/%d",rep,arm))}
    m,e:=lr774Commit(s,p,[]byte("the exact protected publication"));mustOK(t,e)
    if arm<2&&m.bytes<=4096||arm==2&&(m.bytes==0||m.bytes>4096)||arm==3&&m.bytes!=0{t.Fatal("unexpected measured proof range",m)}
    t.Logf("LR774 profile=%s rep=%d arm=%d inside_read_bytes=%d inside_ns=%d",profile,rep,arm,m.bytes,m.ns)
   }}
  })
 }
}
