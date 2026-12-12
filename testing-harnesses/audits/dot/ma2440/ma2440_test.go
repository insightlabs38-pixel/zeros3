package main

import (
 "bytes"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)

type ma2440Extent struct{n int; logical,physical int64}
func ma2440Pages(t *testing.T,root string)ma2440Extent{
 dir:=filepath.Join(root,"journal",journalPartPagesDir)
 es,e:=os.ReadDir(dir);mustOK(t,e)
 var out ma2440Extent
 for _,x:=range es{
  f,e:=x.Info();mustOK(t,e)
  if !f.Mode().IsRegular(){t.Fatal("unexpected page folder entry",x.Name())}
  out.n++
  out.logical+=f.Size()
  out.physical+=allocatedBytes(filepath.Join(dir,x.Name()))
 }
 return out
}
func TestMA2440MultipartPageDiskLifetime(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 dir:=t.TempDir()
 s,e:=openStoreWithFeatures(dir,true,true,false,false,false,storeResearch{binary:true,multipartPages:true})
 mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 show:=func(stage string)ma2440Extent{
  v:=ma2440Pages(t,dir)
  t.Logf("MA2440 row stage=%s files=%d logical=%d allocated=%d",stage,v.n,v.logical,v.physical)
  return v
 }
 show("before")
 a,e:=s.CreateMultipartUpload("b","expire","application/octet-stream",nil);mustOK(t,e)
 b,e:=s.CreateMultipartUpload("b","survivor","application/octet-stream",nil);mustOK(t,e)
 start,seq:=s.journalEnd()
 oldBody:=b4Body(2440,16<<20)
 repBody:=b4Body(2441,16<<20)
 keep:=b4Body(2442,16<<20)
 put:=func(key,id string,body []byte)string{
  tag,err:=s.UploadPart("b",key,id,1,body);mustOK(t,err)
  ps,err:=s.ListParts("b",key,id);mustOK(t,err)
  if len(ps)!=1||ps[0].pages==""||len(ps[0].chunks)<journalPartPageMin{t.Fatal("did not select paged layout",key)}
  return tag
 }
 put("expire",a,oldBody);x:=show("first")
 put("expire",a,oldBody);same:=show("identical-replacement")
 if x!=same{t.Fatal("same native references did not reuse page files")}
 put("expire",a,repBody);y:=show("distinct-replacement")
 if y.n<=x.n{t.Fatal("fixture did not create distinct page files")}
 tag:=put("survivor",b,keep)
 end,_:=s.journalEnd()
 withKeep:=show("two-open")
 mustOK(t,s.AbortMultipartUpload("b","expire",a))
 show("after-abort")
 _,_,e=s.CompleteMultipartUpload("b","survivor",b,[]completedPart{{PartNumber:1,ETag:tag}});mustOK(t,e)
 show("after-complete")
 mustOK(t,s.nsConsolidate(true))
 show("after-checkpoint")
 opt:=defaultMaintOptions()
 opt.Repack=false
 report,e:=s.maintainOnline(t.Context(),opt);mustOK(t,e)
 after:=show("after-online-gc")
 mans,parts,e:=s.journalRoots(start,end,seq);mustOK(t,e)
 if len(mans)!=0||len(parts)!=4 {t.Fatalf("journal dependency history drift: %d manifests %d parts",len(mans),len(parts))}
 t.Logf("MA2440 journal can still decode %d historical part frames; measured file retention %d/%d allocated bytes; maintenance reclaimed %d bytes overall",len(parts),after.physical,withKeep.physical,report.BytesReclaimed)
 mustOK(t,s.Close())
 s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
 show("after-reopen")
 _,got,e:=s.GetObject("b","survivor");mustOK(t,e)
 if !bytes.Equal(got,keep){t.Fatal("survivor changed",fmt.Sprint(len(got)))}
}
