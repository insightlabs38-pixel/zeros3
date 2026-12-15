package main
import (
 "bytes"
 "fmt"
 "os"
 "runtime"
 "slices"
 "testing"
 "time"
)
var ma3936Mode int

func TestMA3936TreeKeyScratch(t *testing.T){
 defer func(){ma3936Mode=0}()
 fixtures:=map[string][][]byte{}
 input,e:=os.ReadDir("../../ma3782/upstream");mustOK(t,e)
 for _,f:=range input{if !f.IsDir(){fixtures["repo-root"]=append(fixtures["repo-root"],[]byte(f.Name()))}}
 for _,length:=range []int{8,64,512,3500}{
  key:=fmt.Sprint(length)
  for i:=range 4096{
   // Changes in the leading group force both early mismatches and long common paths.
   prefix:=fmt.Sprintf("%03d/",i/64)+string(bytes.Repeat([]byte{'x'},length))+"/"
   fixtures[key]=append(fixtures[key],[]byte(prefix+fmt.Sprintf("%05d",i)))
  }
 }
 for _,name:=range []string{"repo-root","8","64","512","3500"}{
  keys:=fixtures[name]
  if len(keys)<20{t.Fatal("empty metadata corpus")}
  slices.SortFunc(keys,bytes.Compare)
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
   ma3936Mode=0
   orig,p0:=produce(false,false)
   edit,p1:=produce(true,true)
   for m:=1;m<=2;m++{
     ma3936Mode=m
     for i:=range 2{
       w,pm:=orig,p0;if i==1{w,pm=edit,p1}
       x,q:=produce(i==1,i==1)
       if x.rows!=w.rows||x.sum!=w.sum||!bytes.Equal(x.first,w.first)||len(q)!=len(pm){t.Fatal("tree identity changed")}
       for id,b:=range pm {if !bytes.Equal(q[id],b){t.Fatal("record page differs")}}
     }
   }
   reps:=9;if testRace{reps=1}
   for j:=range reps{
    for i:=range 3{
     m:=(i+j)%3;ma3936Mode=m
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);start:=time.Now()
     x,_:=produce(j%2==1,j%2==1)
     treeNS:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
     if ((j%2==1)&&x.sum!=edit.sum)||((j%2!=1)&&x.sum!=orig.sum){t.Fatal("paced tree changed")}
     t.Logf("MA3936 price shape=%s rows=%d round=%d arm=%d treens=%d alloc=%d calls=%d",name,len(keys),j,m,treeNS,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
    }
   }
   t.Logf("MA3936 exact: %s canonical rows, leaf pages, sparse edits, root",name)
  })
 }
}
