package main

import(
 "fmt"
 "testing"
)

func TestMA1667PlainFirstPageCapacity(t *testing.T){
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e)
 for _,b:=range []string{"b","empty","small"}{mustOK(t,s.CreateBucket(b))}
 key:=func(i int)string{return fmt.Sprintf("prefix/key-%05d",i)}
 for i:=range 1015 {
  _,e=s.PutObject("b",key(i),[]byte("payload"),"application/octet-stream",nil);mustOK(t,e)
 }
 for i:=range 7{
  _,e=s.PutObject("small",key(i),[]byte("small"),"application/octet-stream",nil);mustOK(t,e)
 }
 mustOK(t,s.nsConsolidate(true))
 mustOK(t,s.DeleteObject("b",key(2)))
 mustOK(t,s.Close())
 s,e=openStore(dir,false,true);mustOK(t,e);defer s.Close()
 p,e:=s.ListObjectsV2("b","","","",1000);mustOK(t,e)
 if len(p.contents)!=1000||cap(p.contents)!=1000||!p.truncated||p.lastConsumedKey!=key(1000){t.Fatal("plain page shape",len(p.contents),cap(p.contents),p.truncated,p.lastConsumedKey)}
 for i,row:=range p.contents{
  j:=i
  if j>=2{j++}
  if row.key!=key(j){t.Fatal("list ordering changed",i,row.key)}
 }
 p,e=s.ListObjectsV2("b","","",p.lastConsumedKey,1000);mustOK(t,e)
 if len(p.contents)!=14||p.truncated||p.contents[0].key!=key(1001){t.Fatal("continuation shape",len(p.contents),p.truncated)}
 p,e=s.ListObjectsV2("small","","","",1000);mustOK(t,e)
 if p.truncated||len(p.contents)!=7||cap(p.contents)!=7{t.Fatal("small reservation",len(p.contents),cap(p.contents))}
 for _,b:=range []string{"b","empty"}{
  p,e=s.ListObjectsV2(b,"missing-prefix/","","",1000);mustOK(t,e)
  if p.contents!=nil{t.Fatal("empty prefix result should not reserve")}
 }
 p,e=s.ListObjectsV2("b","","/","",1000);mustOK(t,e)
 if p.contents!=nil||len(p.commonPrefixes)!=1||p.commonPrefixes[0]!="prefix/"{t.Fatal("delimiter result reservation changed")}
}
