package main

import (
 "fmt"
 "strings"
 "testing"
)
func TestMA3392DefaultMultipartDebt(t *testing.T){
 useProductionLayout(t)
 if nsDebtFloor!=16<<20{t.Fatalf("expected default journal floor, got %d",nsDebtFloor)}
 d:=t.TempDir()
 s,e:=OpenStore(d);mustOK(t,e)
 closed:=false;defer func(){if !closed{s.Close()}}()
 mustOK(t,s.CreateBucket("b"))
 _,e=s.PutObject("b","stable",[]byte("unchanged"),"text/plain",nil);mustOK(t,e)
 keep,e:=s.CreateMultipartUpload("b","stays","text/plain",nil);mustOK(t,e)
 _,e=s.UploadPart("b","stays",keep,1,[]byte("replacement"));mustOK(t,e)
 mustOK(t,s.nsConsolidate(true))
 start,_:=df104Published(s)
 if start<=0||!s.ns.auto||!s.ns.publish{t.Fatal("need real published floor")}
 md:=map[string]string{"label":strings.Repeat("q",1536)}
 const cap=18000
 var n int
 for ;n<cap&&s.journal.end.Load()-start<nsDebtFloor+(256<<10);n++{
   key:=fmt.Sprintf("in-progress/%06d",n)
   id,e:=s.CreateMultipartUpload("b",key,"text/plain",md);mustOK(t,e)
   mustOK(t,s.AbortMultipartUpload("b",key,id))
 }
 s.ns.wg.Wait()
 end,sz:=df104Published(s)
 total:=s.journal.end.Load()-start
 suffix:=s.journal.end.Load()-end
 if end<=start||total<nsDebtFloor||suffix>=nsDebtFloor{t.Fatalf("default floor did not publish: total=%d bound=%d suffix=%d",total,sz,suffix)}
 want:=nsDump(t,s)
 mustOK(t,s.Close());closed=true
 full,e:=openStore(d,false,false);mustOK(t,e)
 if got:=nsDump(t,full);got!=want{t.Fatal("full replay differs")}
 mustOK(t,full.Close())
 reopened,e:=OpenStore(d);mustOK(t,e);defer reopened.Close()
 if got:=nsDump(t,reopened);got!=want{t.Fatal("published replay differs")}
 page,e:=reopened.ListMultipartUploads("b","","","","",1000);mustOK(t,e)
 if len(page.uploads)!=1||page.uploads[0].uploadID!=keep{t.Fatal("active/aborted session membership changed")}
 p,e:=reopened.ListParts("b","stays",keep);mustOK(t,e)
 if len(p)!=1||p[0].size!=11{t.Fatal("durable part was lost")}
 if v,e:=reopened.Verify(true);e!=nil||!v.OK(){t.Fatalf("deep verify: %v %+v",e,v.Issues)}
 t.Logf("MA3392 exact: default floor, cycles=%d journal=%d suffix=%d checkpoint=%d",n,total,suffix,sz)
}
