package main

import (
 "bytes"
 "fmt"
 "net/http/httptest"
 "strings"
 "testing"
)
func TestMA3389NativeMixedJournal(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 for _,shape:=range []string{"dense","tail","gaps"}{
  t.Run(shape,func(t *testing.T){
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   if !s.txnFenced{t.Fatal("must use publication units")}
   mustOK(t,s.CreateBucket("b"))
   repeat:=func(n int){
      md:=map[string]string{"note":strings.Repeat("x",2048)}
      for i:=0;i<n;i++{id,e:=s.CreateMultipartUpload("b","transient","text/plain",md);mustOK(t,e);mustOK(t,s.AbortMultipartUpload("b","transient",id))}
   }
   for i:=0;i<24;i++{
      if shape=="gaps"&&i%6==0&&i>0 {repeat(38)}
      _,e=s.PutObject("b",fmt.Sprintf("k%d",i),[]byte(fmt.Sprintf("body%04d",i)),"text/plain",nil);mustOK(t,e)
   }
   if shape=="tail"{repeat(72)}
   list,e:=txnUnitsOf(dir,s.formatSnapshot(),true,nil);mustOK(t,e)
   if len(list)!=24{t.Fatalf("fenced units %d want 24",len(list))}
   cre:=Credentials{AccessKeyID:"audit", SecretAccessKey:"audit-secret"}
   const region="us-east-1"
   var referenceReads,referenceBytes int64
   for mode:=int32(0);mode<=2;mode++{
      ma3383CoverageMode.Store(mode);defer ma3383CoverageMode.Store(0)
      ma3389Reads.Store(0);ma3389Bytes.Store(0)
      read,e:=OpenStoreShared(dir);mustOK(t,e)
      if read.txnPending!=0{t.Fatalf("degraded shared mode %d pending %d",mode,read.txnPending)}
      rd,b:=ma3389Reads.Load(),ma3389Bytes.Load()
      if rd==0{t.Fatal("no covered-unit checks observed")}
      if mode==0{referenceReads,referenceBytes=rd,b}
      if mode==1&&(rd!=referenceReads||b>referenceBytes){t.Fatalf("trim changed comparison scheduling %d/%d vs %d/%d",rd,b,referenceReads,referenceBytes)}
      if mode==1&&shape=="tail"&&4*b>=referenceBytes{t.Fatalf("tail not isolated %d/%d",b,referenceBytes)}
      srv:=httptest.NewServer(NewServer(read,cre,region))
      for i:=0;i<24;i++{
        if got:=getSyncObjectBytes(t,srv,cre,region,"b",fmt.Sprintf("k%d",i));!bytes.Equal(got,[]byte(fmt.Sprintf("body%04d",i))){t.Fatal("different signed bytes")}
      }
      srv.Close();mustOK(t,read.Close())
      t.Logf("MA3389 shape=%s mode=%d units=%d reads=%d logical-cover-bytes=%d",shape,mode,len(list),rd,b)
   }
  })
 }
 t.Log("MA3389 exact: 216 signed reads from live shared opens")
}
