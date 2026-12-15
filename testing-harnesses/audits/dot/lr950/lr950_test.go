package main

import (
 "bytes"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "slices"
 "testing"
 "time"
)

var lr950Mode int

func TestLR950FullMetadataWalk(t *testing.T){
 defer func(){lr950Mode=0}()
 fixtures:=map[string][][]byte{}
 entries,e:=os.ReadDir("../../ma3782/upstream");mustOK(t,e)
 for _,f:=range entries{if !f.IsDir(){fixtures["repo-root"]=append(fixtures["repo-root"],[]byte(f.Name()))}}
 for _,length:=range []int{0,64,512,1024}{
  name:=fmt.Sprint(length)
  for i:=range 4096 {
   var k []byte
   if length==0 {
    sum:=sha256Sum([]byte(fmt.Sprint(i)))
    k=fmt.Appendf(nil,"%x",sum[:16])
   } else {
    k=fmt.Appendf(nil,"%04d/%s/%05d",i/64,bytes.Repeat([]byte{0xf2},length),i)
   }
   fixtures[name]=append(fixtures[name],k)
  }
 }
 for _,name:=range []string{"repo-root","0","64","512","1024"}{
  t.Run(name,func(t *testing.T){
   keys:=fixtures[name];slices.SortFunc(keys,bytes.Compare)
   pages:=map[[32]byte][]byte{}
   b:=newMetadataTree([32]byte{4,2,9},func(id [32]byte,body []byte)error{pages[id]=bytes.Clone(body);return nil})
   for i,k:=range keys{
     v:=objectEntry{manifestUUID:fmt.Sprintf("%032x",i+1),size:int64(i),contentType:"application/octet-stream",etag:"etag"}
     v.manifestSHA256=sha256Sum(k)
     mustOK(t,b.add(k,&v))
   }
   root,e:=b.finish();mustOK(t,e)
   for _,page:=range pages{
     lr950Mode=0;l,r,e:=decodeMetadataPage(page);mustOK(t,e)
     lr950Mode=1;l1,r1,e:=decodeMetadataPage(page);mustOK(t,e)
     if l!=l1||!reflect.DeepEqual(r,r1){t.Fatal("decoded rows differ")}
     if len(r)>1{
       keep:=bytes.Clone(r1[1].key)
       r1[0].key[0]^=255
       if !bytes.Equal(keep,r1[1].key){t.Fatal("row ownership changed")}
     }
   }
   run:=func(){
      seen,readBytes:=0,0
      rn,pn,e:=walkMetadataTree(root.sum,
        func(id [32]byte)([]byte,error){v,ok:=pages[id];if !ok{return nil,fmt.Errorf("missing generated page")};readBytes+=len(v);return v,nil},
        func(k []byte,v *objectEntry)error{
          if seen>=len(keys)||!bytes.Equal(k,keys[seen])||v.size!=int64(seen)||v.manifestSHA256!=sha256Sum(keys[seen]){return fmt.Errorf("walk differs at %d",seen)}
          seen++;return nil
        })
      mustOK(t,e)
      if readBytes==0||rn!=uint64(len(keys))||seen!=len(keys)||pn!=len(pages){t.Fatal("read count, page count, or row count changed")}
   }
   n:=7;if testRace{n=1}
   for round:=range n{
    for _,mode:=range []int{round%2,1-round%2}{
     lr950Mode=mode
     var a,z runtime.MemStats
     runtime.GC();runtime.ReadMemStats(&a)
     clock:=time.Now();run();ns:=time.Since(clock).Nanoseconds()
     runtime.ReadMemStats(&z)
     t.Logf("LR950 price shape=%s pages=%d rows=%d round=%d arm=%d ns=%d bytes=%d calls=%d",name,len(pages),len(keys),round,mode,ns,z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
    }
   }
   t.Logf("LR950 exact: %s all pages, row ownership, ordered authenticated walk",name)
  })
 }
}
