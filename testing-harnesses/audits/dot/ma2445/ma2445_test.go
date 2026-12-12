package main
import (
 "bytes"
 "fmt"
 "io/fs"
 "os"
 "path/filepath"
 "testing"
)
func ma2445Extent(t *testing.T,path string)(n int,z int64){
 e:=filepath.WalkDir(path,func(p string,d fs.DirEntry,e error)error{
  if e!=nil{return e}
  if d.Type().IsRegular(){n++;z+=allocatedBytes(p)}
  return nil
 })
 if os.IsNotExist(e){return 0,0}
 mustOK(t,e)
 return
}
func TestMA2445MultipartInlineVsPages(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 for _,shape:=range []struct{n string;size int}{{"16MiB",16<<20},{"72MiB",72<<20}}{
  for _,pages:=range []bool{false,true}{
   t.Run(fmt.Sprintf("%s/%t",shape.n,pages),func(t *testing.T){
    dir:=t.TempDir()
    opt:=storeResearch{binary:true,multipartPages:pages}
    s,e:=openStoreWithFeatures(dir,true,true,true,false,false,opt);mustOK(t,e)
    mustOK(t,s.CreateBucket("b"))
    record:=func(stage string){
     _,j:=ma2445Extent(t,filepath.Join(dir,"journal"))
     n,p:=ma2445Extent(t,filepath.Join(dir,"journal",journalPartPagesDir))
     _,all:=ma2445Extent(t,dir)
     t.Logf("MA2445 row shape=%s pages=%v stage=%s journal=%d page_files=%d page_bytes=%d store=%d",shape.n,pages,stage,j,n,p,all)
    }
    record("empty")
    a,e:=s.CreateMultipartUpload("b","a","application/octet-stream",nil);mustOK(t,e)
    c,e:=s.CreateMultipartUpload("b","c","application/octet-stream",nil);mustOK(t,e)
    body:=b4Body(11191,shape.size);replacement:=b4Body(11192,shape.size);survivor:=b4Body(11193,shape.size)
    put:=func(k,id string,b []byte)string {
     tag,e:=s.UploadPart("b",k,id,1,b);mustOK(t,e)
     ps,e:=s.ListParts("b",k,id);mustOK(t,e)
     if len(ps)!=1||len(ps[0].chunks)<journalPartPageMin||(ps[0].pages!="")!=pages{t.Fatal("wrong metadata lane")}
     return tag
    }
    put("a",a,body);record("first")
    put("a",a,body);record("duplicate")
    put("a",a,replacement);record("replace")
    tag:=put("c",c,survivor);record("loaded")
    mustOK(t,s.AbortMultipartUpload("b","a",a))
    _,_,e=s.CompleteMultipartUpload("b","c",c,[]completedPart{{PartNumber:1,ETag:tag}});mustOK(t,e)
    record("retired")
    mustOK(t,s.nsConsolidate(true));record("checkpoint")
    mo:=defaultMaintOptions();mo.Repack=false
    _,e=s.maintainOnline(t.Context(),mo);mustOK(t,e);record("maintenance")
    mustOK(t,s.Close())
    s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
    _,got,e:=s.GetObject("b","c");mustOK(t,e)
    if !bytes.Equal(survivor,got){t.Fatal("physical comparison changed data")}
    record("reopen")
   })
  }
 }
}
