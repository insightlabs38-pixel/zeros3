package main

import (
 "fmt"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestMA3396SignedTail(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 d:=t.TempDir()
 s,e:=OpenStore(d);mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 for i:=0;i<15;i++{
   _,e=s.PutObject("b",fmt.Sprintf("k%d",i),[]byte(fmt.Sprintf("body%d",i)),"text/plain",nil);mustOK(t,e)
 }
 for i:=0;i<40;i++{
   k:=fmt.Sprintf("mpu/%d",i)
   id,e:=s.CreateMultipartUpload("b",k,"text/plain",map[string]string{"label":strings.Repeat("a",1536)})
   mustOK(t,e);mustOK(t,s.AbortMultipartUpload("b",k,id))
 }
 u,e:=txnUnitsOf(d,s.formatSnapshot(),true,nil);mustOK(t,e)
 if len(u)!=15{t.Fatalf("units=%d",len(u))}
 v:=s.journal.end.Load()
 old:=max(int64(len(u[0].frames)),min(txnReadWindow,v-u[0].off))
 used:=txnCoveredReadSize(u,0,v)
 if used!=u[len(u)-1].end()-u[0].off||4*used>=old {t.Fatalf("wanted shorter covered tail: stock=%d trim=%d",old,used)}
 r,e:=OpenStoreShared(d);mustOK(t,e);defer r.Close()
 if r.txnPending!=0{t.Fatalf("unexpected pending %d",r.txnPending)}
 creds:=Credentials{AccessKeyID:"audit",SecretAccessKey:"audit-secret"}
 const region="us-east-1"
 ts:=httptest.NewServer(NewServer(r,creds,region));defer ts.Close()
 for i:=0;i<15;i++{
   if got:=getSyncObjectBytes(t,ts,creds,region,"b",fmt.Sprintf("k%d",i));string(got)!=fmt.Sprintf("body%d",i){t.Fatalf("wrong signed key %d",i)}
 }
 t.Logf("MA3396 exact: shared signed bytes, fully checked intervals, original tail %d trimmed %d",old,used)
}
