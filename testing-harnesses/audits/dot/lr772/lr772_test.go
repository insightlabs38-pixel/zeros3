package main

import (
 "bytes"
 "crypto/md5"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "fmt"
 "io"
 "testing"
)

var lr772ErrConflict=errors.New("audit: exact key changed")
var lr772ErrUnknown=errors.New("audit: journal proof unavailable")
type lr772Verified struct{store *Store; cut lr769Mark; bucket,key string}
func lr772Proof(s *Store, observation lr769Mark,bucket,key string,bound int64)(lr772Verified,error){
 end:=lr769Cut(s.journal)
 var src io.ReaderAt=s.journal.f
 if s.journal.log!=nil{src=s.journal.log}
 verdict,e:=lr769Read(src,observation,end,bound,bucket,[]string{key})
 if e!=nil{return lr772Verified{},fmt.Errorf("%w: %v",lr772ErrUnknown,e)}
 if verdict[key]{return lr772Verified{},lr772ErrConflict}
 return lr772Verified{s,end,bucket,key},nil
}
func lr772Publish(s *Store, proof lr772Verified,body []byte,finalBound int64)(*objectEntry,error){
 if proof.store!=s{return nil,lr772ErrUnknown}
 digest:=sha256.Sum256(body)
 if _,e:=s.casWriteSum(digest,body);e!=nil{return nil,e}
 h:=md5.Sum(body)
 man:=buildManifestV1FromRefs([]chunkRef{{SHA256:hex.EncodeToString(digest[:]),Length:int64(len(body))}},
  int64(len(body)),digest,hex.EncodeToString(h[:]),"application/octet-stream",nil)
 i:=publicationIntent{bucket:proof.bucket,key:proof.key,man:man}
 i.check=func(cur *objectEntry,exists bool)error{
  if exists{return lr772ErrConflict}
  _,e:=lr772Proof(s,proof.cut,proof.bucket,proof.key,finalBound)
  return e
 }
 var published *objectEntry
 err:=s.submitSerialMutation(func()error{
  var e error
  published,e=s.publishNew(i,true)
  return e
 })
 return published,err
}

func TestLR772GuardedPublicationThroughOrderedWriter(t *testing.T){
 for _,profile:=range []string{"ungrouped","j2"}{
  t.Run(profile,func(t *testing.T){
   format:=""
   if profile=="j2"{format="j2"}
   t.Setenv("ZEROS3_JOURNAL_FORMAT",format)
   lr772CheckLayout(t,profile)
  })
 }
}

func lr772CheckLayout(t *testing.T,profile string){
 for _,lane:=range []string{"only_unrelated","late_create_delete","too_many_new_records","proof_different_open"} {
  t.Run(lane,func(t *testing.T){
   dir:=t.TempDir()
   s,openErr:=OpenStore(dir);mustOK(t,openErr)
   closed:=false
   t.Cleanup(func(){if !closed{s.Close()}})
   mustOK(t,s.CreateBucket("b"))
   if (s.journal.group!=nil)!=(profile=="j2"){t.Fatal("wrong journal layout",profile)}
   key:="observed-absent";const b="b"
   observed:=lr769Cut(s.journal)
   n:=20
   for i:=range n{
    _,e:=s.PutObject(b,fmt.Sprintf("background/%02d",i),[]byte("x"),"text/plain",nil);mustOK(t,e)
   }
   proof,e:=lr772Proof(s,observed,b,key,64<<10);mustOK(t,e)
   doc:=[]byte("the intended new unpublished bytes")
   lhs:=lr769Cut(s.journal)
   switch lane{
   case "late_create_delete":
    _,e=s.PutObject(b,key,[]byte("independent"),"text/plain",nil);mustOK(t,e)
    mustOK(t,s.DeleteObject(b,key))
    zero:=0
    plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:b,Key:key,KeepLast:&zero});mustOK(t,e)
    mustOK(t,s.ApplyHistoryPrune(&plan))
   case "only_unrelated":
    _,e=s.PutObject(b,"different",[]byte("later but unrelated"),"text/plain",nil);mustOK(t,e)
   case "too_many_new_records":
    for i:=range 12{
     _,e=s.PutObject(b,fmt.Sprintf("later/%02d",i),[]byte("x"),"text/plain",nil);mustOK(t,e)
    }
   case "proof_different_open":
    mustOK(t,s.Close());closed=true
    other,e:=OpenStore(dir);mustOK(t,e)
    t.Cleanup(func(){other.Close()})
    if got:=lr769Cut(other.journal);got!=proof.cut{t.Fatalf("same-directory reopen did not retain numeric cut: got %+v before %+v",got,proof.cut)}
    if _,e=lr772Publish(other,proof,doc,64<<10);!errors.Is(e,lr772ErrUnknown){t.Fatal("cross-open proof accepted",e)}
    if _,e=other.lookupObject(b,key);!errors.Is(e,errNoSuchKey){t.Fatal("unexpected object published",e)}
    return
   }
   before:=lr769Cut(s.journal)
   if before.seq<=lhs.seq{t.Fatal("late control did not append to the log")}
   cap:=int64(64<<10)
   want:=lr772ErrConflict
   if lane=="too_many_new_records"{cap=64;want=lr772ErrUnknown}
   entry,e:=lr772Publish(s,proof,doc,cap)
   final:=lr769Cut(s.journal)
   t.Logf("LR772 lane=%s profile=%s checked_through=%d actual_before=%d final=%d suffix_bytes=%d error=%v",
    lane,profile,proof.cut.seq,before.seq,final.seq,before.end-proof.cut.end,e)
   if lane=="only_unrelated"{
    mustOK(t,e)
    if entry.seq!=final.seq||final.seq!=before.seq+1 {t.Fatal("did not publish precisely once")}
    _,got,e:=s.GetObject(b,key);mustOK(t,e)
    if !bytes.Equal(doc,got){t.Fatal("new destination differed")}
    return
   }
   if !errors.Is(e,want)||final!=before {t.Fatal("guard failure changed visibility",e)}
   if _,e=s.lookupObject(b,key);!errors.Is(e,errNoSuchKey){t.Fatal("rejected key became current",e)}
  })
 }
}
