package main
import (
 "bytes"
 "fmt"
 "io/fs"
 "path/filepath"
 "strings"
 "hash"
 "crypto/sha256"
 "runtime"
 "slices"
 "testing"
 "time"
)
var ma3946Mode int

func TestMA3946PathCorpus(t *testing.T){
 defer func(){ma3946Mode=0}()
 fixtures:=map[string][][]byte{}
 root:=filepath.Join(runtime.GOROOT(),"src")
 e:=filepath.WalkDir(root,func(p string,d fs.DirEntry,e error)error{
   if e!=nil{return e}
   if !d.Type().IsRegular(){return nil}
   r,e:=filepath.Rel(root,p);if e!=nil{return e}
   fixtures["unmodified"]=append(fixtures["unmodified"],[]byte(filepath.ToSlash(r)))
   n:=len(fixtures["unmodified"])
   short:=("plain/"+r)
   var backed string
   if n%7==0{
     backed=fmt.Sprintf("large/%02d/%s/%s",n%31,strings.Repeat("L",880),r)
     if len(backed)>1024 {backed=fmt.Sprintf("large/%02d/%s/%x",n%31,strings.Repeat("L",880),sha256Sum([]byte(r)))}
   }else{backed=short}
   fixtures["sparse-long"]=append(fixtures["sparse-long"],[]byte(backed))
   flat:=fmt.Sprintf("middle/%02d/%s/%s",n%31,strings.Repeat("S",480),r)
   fixtures["hierarchical"]=append(fixtures["hierarchical"],[]byte(flat))
   return nil
 });mustOK(t,e)
 for _,name:=range []string{"unmodified","sparse-long","hierarchical"}{
  keys:=fixtures[name]
  if len(keys)<4096{t.Fatal("unexpectedly small Go source tree")}
   if testRace{keys=keys[:4096]}
  slices.SortFunc(keys,bytes.Compare)
  var digest hash.Hash=sha256.New()
  for _,k:=range keys{digest.Write(k);digest.Write([]byte{0})}
  t.Logf("MA3946 corpus %s rows=%d SHA256=%x",name,len(keys),digest.Sum(nil))
  t.Run(name,func(t *testing.T){
   produce:=func(edit, adversarial bool)(metadataPageNode,map[[32]byte][]byte){
    pages:=map[[32]byte][]byte{}
    b:=newMetadataTree([32]byte{3,9,2,6},func(sum [32]byte,data []byte)error{
      pages[sum]=bytes.Clone(data);return nil
    })
    var borrowed []byte
    for i,k:=range keys {
      entry:=objectEntry{manifestUUID:fmt.Sprintf("%032x",i+1),size:int64(i),contentType:"application/octet-stream",etag:"abc"}
      entry.manifestSHA256=sha256Sum(k)
      if edit&&i==len(keys)/3{entry.etag="edited"}
      if adversarial && i==len(keys)/3 {
        mustOK(t,b.flushLeaf())
        if b.add(keys[i-1],&entry)==nil {t.Fatal("duplicate after flush was accepted")}
        if b.add(keys[0],&entry)==nil {t.Fatal("out-of-order after flush was accepted")}
      }
      borrowed=append(borrowed[:0],k...)
      mustOK(t,b.add(borrowed,&entry))
      if adversarial{for j:=range borrowed{borrowed[j]^=255}}
    }
    o,e:=b.finish();mustOK(t,e)
    return o,pages
   }
   ma3946Mode=0
   orig,p0:=produce(false,false)
   edit,p1:=produce(true,true)
   for m:=1;m<=3;m++{
     ma3946Mode=m
     for i:=range 2{
       w,pm:=orig,p0;if i==1{w,pm=edit,p1}
       x,q:=produce(i==1,i==1)
       if x.rows!=w.rows||x.sum!=w.sum||!bytes.Equal(x.first,w.first)||len(q)!=len(pm){t.Fatal("tree identity changed")}
       for id,b:=range pm {if !bytes.Equal(q[id],b){t.Fatal("record page differs")}}
     }
   }
   reps:=7;if testRace{reps=1}
   for j:=range reps{
    for i:=range 4{
     m:=(i+j)%4;ma3946Mode=m
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);start:=time.Now()
     x,_:=produce(j%2==1,j%2==1)
     treeNS:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
     if ((j%2==1)&&x.sum!=edit.sum)||((j%2!=1)&&x.sum!=orig.sum){t.Fatal("paced tree changed")}
     t.Logf("MA3946 price shape=%s rows=%d round=%d arm=%d treens=%d alloc=%d calls=%d",name,len(keys),j,m,treeNS,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
    }
   }
   t.Logf("MA3946 exact: %s canonical rows, leaf pages, sparse edits, root",name)
  })
 }
}
