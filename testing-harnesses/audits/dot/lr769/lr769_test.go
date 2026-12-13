package main

import (
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "testing"
 "time"
)

type lr769Mark struct{ end int64; seq uint64 }
type lr769CountReader struct{ io.ReaderAt; bytes, calls int }
func (r *lr769CountReader) ReadAt(b []byte, o int64)(int,error){
 n,e:=r.ReaderAt.ReadAt(b,o);r.bytes+=n;r.calls++;return n,e
}

func lr769Cut(j *Journal) lr769Mark {
 j.mu.Lock();defer j.mu.Unlock()
 return lr769Mark{j.writeOffset,j.nextSeq-1}
}

func lr769Name(r journalRecord)(bucket,key string, all bool, err error){
 // Any unknown type is indeterminate, not silently irrelevant.
 switch r.recType {
 case recordTypePutObjectRootV2:
  if journalIsBinPut(r.payload){
   var p journalPutPayloadV2
   var h journalArchivedVersionPayload
   var sum [32]byte
   _,_,err=decodeJournalBinPutTo(r.payload,&p,&h,&sum,nil,new(string))
   return p.Bucket,p.Key,false,err
  }
 case recordTypeDeleteObjectRootV2:
  if len(r.payload)>=4 && string(r.payload[:4])==journalBinDelete{
   var p journalDeleteObjectPayloadV2
   _,err=decodeJournalBinDeleteTo(r.payload,&p,nil,new(string))
   return p.Bucket,p.Key,false,err
  }
 case recordTypeCreateBucket,recordTypeDeleteBucket:
  all=true
 case recordTypePutObjectRoot,recordTypeDeleteObjectRoot,recordTypeCompleteMultipartUpload,recordTypeCompleteMultipartUploadV2:
 case recordTypeCreateMultipartUpload,recordTypeUploadPart,recordTypeAbortMultipartUpload,recordTypePruneHistory:
  return "","",false,nil
 default:
  return "","",false,errors.New("unclassified frame")
 }
 var p struct{Bucket string `json:"bucket"`; Key string `json:"key"`}
 if err=json.Unmarshal(r.payload,&p);err==nil && p.Bucket=="" {err=errors.New("missing bucket")}
 return p.Bucket,p.Key,all,err
}

func lr769Read(r io.ReaderAt, start, end lr769Mark, max int64, bucket string, keys []string)(map[string]bool,error){
 if end.end<start.end || end.seq<start.seq || end.end-start.end>max {return nil,errors.New("unavailable bounded suffix")}
 hits:=make(map[string]bool,len(keys))
 for _,k:=range keys {hits[k]=false}
 if start==end {return hits,nil}
 valid,last,_,applyErr,err:=replayJournalRange(r,start.end,end.end,start.seq,false,func(row journalRecord)error{
  b,k,all,e:=lr769Name(row);if e!=nil {return e}
  if b!=bucket {return nil}
  if all {for k:=range hits{hits[k]=true};return nil}
  if _,ok:=hits[k];ok {hits[k]=true}
  return nil
 })
 if err!=nil || applyErr!=nil || valid!=end.end || last!=end.seq {return nil,fmt.Errorf("inexact suffix: valid=%d last=%d apply=%v scan=%v",valid,last,applyErr,err)}
 return hits,nil
}

func TestLR769JournalSuffixSharing(t *testing.T){
 for _,mode:=range []string{"off","put","auto"} {
  t.Run(mode,func(t *testing.T){
   t.Setenv("ZEROS3_JOURNAL_COMPACT",mode)
   s,_:=newBucketStore(t); const b="b"
   begin:=lr769Cut(s.journal)
   keys:=make([]string,32)
   for i:=range keys {keys[i]=fmt.Sprintf("fingerprint/%02d",i)}
   for i:=0;i<180;i++{
    k:=fmt.Sprintf("unrelated/%05d",i)
    if i==53 {k=keys[11]}
    if i==99 {k=keys[25]}
    _,e:=s.PutObject(b,k,[]byte("same source bytes"),"text/plain",nil);mustOK(t,e)
   }
   mustOK(t,s.DeleteObject(b,keys[11]))
   zero:=0
   plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:b,Key:keys[11],KeepLast:&zero});mustOK(t,e)
   mustOK(t,s.ApplyHistoryPrune(&plan))
   history,cur,e:=s.ListVersions(b,keys[11]);mustOK(t,e)
   if len(history)!=0||cur!=nil {t.Fatal("history was not actually pruned")}
   end:=lr769Cut(s.journal)
   var backing io.ReaderAt=s.journal.f; if s.journal.log!=nil {backing=s.journal.log}; if s.journal.group!=nil {t.Skip("fixture restricted to an ungrouped journal")}
   for repeat:=0;repeat<5;repeat++ {
    separate,shared:=&lr769CountReader{ReaderAt:backing},&lr769CountReader{ReaderAt:backing}
    a:=func(){
     for i,k:=range keys{
      res,e:=lr769Read(separate,begin,end,1<<20,b,keys[i:i+1]);mustOK(t,e)
      if res[k]!=(i==11||i==25) {t.Fatal("unexpected key result",k,res)}
     }
    }
    z:=func(){
     res,e:=lr769Read(shared,begin,end,1<<20,b,keys);mustOK(t,e)
     if len(res)!=len(keys){t.Fatal("unexpected coverage",len(res))}
     for i,k:=range keys{if res[k]!=(i==11||i==25){t.Fatal("unexpected key result",k,res)}}
    }
    var nsA,nsZ int64
    if repeat%2==0 {now:=time.Now();a();nsA=time.Since(now).Nanoseconds();now=time.Now();z();nsZ=time.Since(now).Nanoseconds()}else{now:=time.Now();z();nsZ=time.Since(now).Nanoseconds();now=time.Now();a();nsA=time.Since(now).Nanoseconds()}
    if shared.bytes*32!=separate.bytes || shared.calls*32!=separate.calls {t.Fatal("unexpected I/O counts")}
    t.Logf("LR769 mode=%s rep=%d span=%d records=%d separate_reads=%d shared_reads=%d separate_bytes=%d shared_bytes=%d separate_ns=%d shared_ns=%d",mode,repeat,end.end-begin.end,end.seq-begin.seq,separate.calls,shared.calls,separate.bytes,shared.bytes,nsA,nsZ)
   }
   noRead:=&lr769CountReader{ReaderAt:backing}
   if _,e=lr769Read(noRead,begin,end,16,b,keys);e==nil||noRead.calls!=0{t.Fatal("read past budget")}
   if _,e=lr769Read(noRead,begin,lr769Mark{end.end-1,end.seq},1<<20,b,keys);e==nil{t.Fatal("accepted truncated proof")}
  })
 }
}
