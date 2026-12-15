package main

import (
 "fmt"
 "testing"
)

func TestMA3386MultipartOnlyDebt(t *testing.T){
 useProductionLayout(t)
 df104LowDebtFloor(t,8<<10)
 for _,enabled:=range []bool{false,true}{
  t.Run(fmt.Sprintf("trigger=%t",enabled),func(t *testing.T){
    ma3386MPUDebt.Store(enabled);defer ma3386MPUDebt.Store(false)
    d:=t.TempDir()
    s,e:=OpenStore(d);mustOK(t,e)
    if !s.ns.auto||!s.ns.publish{t.Fatal("checkpoint lane not active")}
    mustOK(t,s.CreateBucket("b"))
    control:=[]byte("keep me")
    _,e=s.PutObject("b","stable",control,"text/plain",nil);mustOK(t,e)
    mustOK(t,s.nsConsolidate(true))
    start,_:=df104Published(s)
    if start<=0{t.Fatal("baseline checkpoint not installed")}
    var lastSize int64
    var moved int
    for j:=0;j<6;j++{
       old,_:=df104Published(s)
       for i:=0;i<24;i++{
          key:=fmt.Sprintf("upload/%d/%d",j,i)
          id,e:=s.CreateMultipartUpload("b",key,"text/plain",nil);mustOK(t,e)
          _,e=s.UploadPart("b",key,id,1,[]byte("first"));mustOK(t,e)
          _,e=s.UploadPart("b",key,id,1,[]byte("replacement"));mustOK(t,e)
          if i%8!=0 {mustOK(t,s.AbortMultipartUpload("b",key,id))}
       }
       s.ns.wg.Wait()
       end,sz:=df104Published(s)
       if end>old{moved++}
       lastSize=sz
    }
    end,_:=df104Published(s)
    suffix:=s.journal.end.Load()-end
    t.Logf("MA3386 trigger=%t publications-at-least=%d initial=%d latest=%d suffix=%d checkpoint=%d",enabled,moved,start,end,suffix,lastSize)
    if enabled {
       if moved<3||suffix>4*max(lastSize,nsDebtFloor){t.Fatal("multipart check did not price replay debt")}
    } else if end!=start||suffix<6*nsDebtFloor { t.Fatal("multipart-only witness did not isolate the absent trigger") }
    want:=nsDump(t,s)
    mustOK(t,s.Close())
    fresh,e:=openStore(d,false,false);mustOK(t,e)
    if got:=nsDump(t,fresh);got!=want{t.Fatal("full replay differs")}
    mustOK(t,fresh.Close())
    reopened,e:=OpenStore(d);mustOK(t,e);defer reopened.Close()
    if got:=nsDump(t,reopened);got!=want{t.Fatal("checkpoint restart differs")}
    page,e:=reopened.ListMultipartUploads("b","upload/","","","",1000);mustOK(t,e)
    if len(page.uploads)!=18{t.Fatalf("retained uploads %d want 18",len(page.uploads))}
    for _,u:=range page.uploads{
       p,e:=reopened.ListParts("b",u.key,u.uploadID);mustOK(t,e)
       if len(p)!=1||p[0].size!=11{t.Fatal("part replacement lost at replay")}
    }
    if v,e:=reopened.Verify(true);e!=nil||!v.OK(){t.Fatalf("verification: %v %v",e,v.Issues)}
  })
 }
 t.Log("MA3386 exact: multipart-only churn, live parts, and checkpoint/full replay")
}
