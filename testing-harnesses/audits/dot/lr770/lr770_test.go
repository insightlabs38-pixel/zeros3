package main

import (
 "errors"
 "fmt"
 "testing"
)

func TestLR770BoundarySurvivesSealButMustBeCurrent(t *testing.T){
 for _,mode:=range []string{"put","auto"}{
  t.Run(mode,func(t *testing.T){
   t.Setenv("ZEROS3_JOURNAL_COMPACT",mode)
   s,_:=newBucketStore(t)
   const b="b"
   const retired="recent-deleted"
   const late="late-deleted"
   begin:=lr769Cut(s.journal)
   put:=func(key string){
    _,e:=s.PutObject(b,key,[]byte("content"),"text/plain",nil);mustOK(t,e)
   }
   put(retired)
   mustOK(t,s.DeleteObject(b,retired))
   zero:=0
   prune,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:b,Key:retired,KeepLast:&zero});mustOK(t,e)
   mustOK(t,s.ApplyHistoryPrune(&prune))
   hist,entry,e:=s.ListVersions(b,retired);mustOK(t,e)
   if len(hist)!=0||entry!=nil {t.Fatal("did not really prune")}
   for i:=range 200 {put(fmt.Sprintf("different/%d",i))}
   endPrefix:=lr769Cut(s.journal)
   sealed,e:=s.maintainJournalSeal(1);mustOK(t,e)
   if sealed.SealedEnd!=endPrefix.end||!sealed.Punched||s.journal.log==nil{
    t.Fatalf("not an actual sealed, punched prefix: %+v",sealed)
   }
   put("active/001")
   cut:=lr769Cut(s.journal)
   keys:=[]string{retired,late,"untouched"}
   oldRead:=&lr769CountReader{ReaderAt:s.journal.log}
   res,e:=lr769Read(oldRead,begin,cut,1<<20,b,keys);mustOK(t,e)
   if !res[retired]||res[late]||res["untouched"]{t.Fatal("sealed/active combined classification differed",res)}
   if _,e=lr769Read(s.journal.f,begin,cut,1<<20,b,keys);e==nil{t.Fatal("raw punched file treated as complete proof")}
   put(late)
   mustOK(t,s.DeleteObject(b,late))
   if _,e=s.lookupObject(b,late);!errors.Is(e,errNoSuchKey){t.Fatal("later target not absent",e)}
   var checked lr769Mark
   reread:=&lr769CountReader{ReaderAt:s.journal.log}
   e=s.submitSerialMutation(func()error{
    checked=lr769Cut(s.journal)
    changes,e:=lr769Read(reread,cut,checked,1<<20,b,keys)
    if e!=nil{return e}
    if !changes[late]||changes[retired]||changes["untouched"]{return fmt.Errorf("added suffix classification differed: %v",changes)}
    return nil
   })
   mustOK(t,e)
   if checked.seq<=cut.seq||oldRead.bytes<=reread.bytes{t.Fatal("failed to exercise incremental validation")}
   t.Logf("LR770 mode=%s first=%d seal=%d cut=%d latest=%d first_bytes=%d increment_bytes=%d punched=%t",
    mode,begin.seq,endPrefix.seq,cut.seq,checked.seq,oldRead.bytes,reread.bytes,sealed.Punched)
  })
 }
}
