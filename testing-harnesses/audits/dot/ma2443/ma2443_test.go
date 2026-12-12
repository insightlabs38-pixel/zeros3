package main
import (
 "fmt"
 "slices"
 "testing"
)
func TestMA2443ExactCommonPrefixSlice(t *testing.T){
 for _,d:=range []string{"/","<>","猫",""}{
  s:=&Store{buckets:map[string]*bucketEntry{"b":{}},uploads:map[string]*multipartUpload{}}
  for i:=range 1201{
   k:=fmt.Sprintf("base/%03d%s🐕/%04d",i%29,d,i%37)
   if i%5==0{k=fmt.Sprintf("base/plain-%04d",i)}
   id:=fmt.Sprintf("u-%05d",i)
   s.uploads[id]=&multipartUpload{bucket:"b",uploadID:id,key:k}
  }
  for _,p:=range []string{"","base/","base/00","missing"}{
   for _,m:=range []string{"","base/001"+d,"base/018"+d+"🐕/0005","base/plain-0020","zzzz"}{
    for _,id:=range []string{"","u-00022"}{
     for _,max:=range []int{0,1,8,1000}{
      a,e:=s.ma2443StockMultipartUploads("b",p,d,m,id,max);mustOK(t,e)
      b,e:=s.ListMultipartUploads("b",p,d,m,id,max);mustOK(t,e)
      if a.truncated!=b.truncated||a.nextKeyMarker!=b.nextKeyMarker||a.nextUploadIDMarker!=b.nextUploadIDMarker||!slices.Equal(a.uploads,b.uploads)||!slices.Equal(a.commonPrefixes,b.commonPrefixes){
       t.Fatalf("different grouping %q %q %q %q %d",p,d,m,id,max)
      }
     }
    }
   }
  }
 }
}
