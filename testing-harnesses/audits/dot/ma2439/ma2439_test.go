package main

import (
 "cmp"
 "fmt"
 "slices"
 "strings"
 "testing"
)

func ma2439Cmp(a,b ma2437Unit)int {
 if c:=cmp.Compare(a.k,b.k);c!=0{return c}
 if a.group&&b.group{return 0}
 return cmp.Compare(a.u.uploadID,b.u.uploadID)
}

type ma2439Heap struct{
 cap int
 a []ma2437Unit
 g map[string]int
}
func (h *ma2439Heap) swap(a,b int){
 h.a[a],h.a[b]=h.a[b],h.a[a]
 if h.a[a].group{h.g[h.a[a].k]=a}
 if h.a[b].group{h.g[h.a[b].k]=b}
}
func (h *ma2439Heap) save(i int,u ma2437Unit){h.a[i]=u;if u.group{h.g[u.k]=i}}
func (h *ma2439Heap) add(u ma2437Unit){
 if u.group {
  if i,ok:=h.g[u.k];ok {
   v:=h.a[i].u
   if cmp.Or(cmp.Compare(u.u.key,v.key),cmp.Compare(u.u.uploadID,v.uploadID))>0{h.a[i].u=u.u}
   return
  }
 }
 if len(h.a)<h.cap{
  i:=len(h.a);h.a=append(h.a,u)
  if u.group{h.g[u.k]=i}
  for i>0{
   parent:=(i-1)/2
   if ma2439Cmp(h.a[parent],h.a[i])>=0{break}
   h.swap(parent,i);i=parent
  }
  return
 }
 if ma2439Cmp(u,h.a[0])>=0{return}
 if old:=h.a[0];old.group{delete(h.g,old.k)}
 h.save(0,u)
 for i:=0;i*2+1<len(h.a);{
  j:=i*2+1
  if j+1<len(h.a)&&ma2439Cmp(h.a[j],h.a[j+1])<0{j++}
  if ma2439Cmp(h.a[i],h.a[j])>=0{break}
  h.swap(i,j);i=j
 }
}

func ma2439Group(s *Store,bucket,prefix,delim,key,id string,limit int)(p listMultipartUploadsPage,e error){
 if delim==""||limit<=0||limit>1000{return s.ma2437SliceMultipartUploads(bucket,prefix,delim,key,id,limit)}
 if key==""{id=""}
 s.mu.Lock()
 if _,ok:=s.buckets[bucket];!ok{s.mu.Unlock();return p,errNoSuchBucket}
 var rows []*multipartUpload
 for _,u:=range s.uploads{
  if u.bucket==bucket&&strings.HasPrefix(u.key,prefix)&&afterMultipartMarker(u.key,u.uploadID,key,id){rows=append(rows,u)}
 }
 s.mu.Unlock()
 now:=min(limit+1,len(rows))
 h:=ma2439Heap{cap:now,a:make([]ma2437Unit,0,now),g:make(map[string]int)}
 for _,u:=range rows{
  idx:=strings.Index(u.key[len(prefix):],delim)
  if idx==-1{h.add(ma2437Unit{k:u.key,u:u});continue}
  cp:=u.key[:len(prefix)+idx+len(delim)]
  if cp>key{h.add(ma2437Unit{k:cp,u:u,group:true})}
 }
 slices.SortFunc(h.a,ma2439Cmp)
 if len(h.a)>limit{
  p.truncated=true
  v:=h.a[limit-1].u
  p.nextKeyMarker,p.nextUploadIDMarker=v.key,v.uploadID
  h.a=h.a[:limit]
 }
 for _,v:=range h.a{
  if v.group{p.commonPrefixes=append(p.commonPrefixes,v.k)}else{p.uploads=append(p.uploads,v.u)}
 }
 return
}

func TestMA2439BoundedGroupedCursor(t *testing.T){
 ma2417Modern.Store(true);defer ma2417Modern.Store(false)
 for _,d:=range []string{"::","/","猫",""}{
  s:=ma2417Uploads(0)
  for i:=range 2500 {
   id:=fmt.Sprintf("u-%06d",i)
   k:=fmt.Sprintf("p-%03d%sa-%03d",i%123,d,i%19)
   if i%3==0{k=fmt.Sprintf("p-%03dZ",i%163)}
   s.uploads[id]=&multipartUpload{bucket:"b",uploadID:id,key:k}
  }
  for _,prefix:=range []string{"","p-0","p-012","none"}{
   for _,k:=range []string{"","p-012"+d,"p-012"+d+"a-004","END","p-160Z"}{
    for _,u:=range []string{"","u-001803"}{
     for _,max:=range []int{0,1,17,128,1000}{
      want,e:=s.ListMultipartUploads("b",prefix,d,k,u,max);mustOK(t,e)
      got,e:=ma2439Group(s,"b",prefix,d,k,u,max);mustOK(t,e)
      if !ma2437Exact(got,want){t.Fatalf("exact cursor drift %q %q %q %q %d",d,prefix,k,u,max)}
     }
    }
   }
  }
 }
}
var ma2439Out listMultipartUploadsPage
func BenchmarkMA2439(b *testing.B){
 for _,row:=range []struct{name string;groups,max int;marker string}{{"dense8",31,8,""},{"dense1000",31,1000,""},{"mid100",1133,100,""},{"random1000",32768,1000,""},{"late100",32768,100,"root/27000/27000"}}{
  s:=ma2417Uploads(0)
  for i:=range 32768{
   id:=fmt.Sprintf("u-%06d",i);k:=fmt.Sprintf("root/%05d/%05d",i%row.groups,i)
   if i%7==0{k=fmt.Sprintf("root/%05dZ",i)}
   s.uploads[id]=&multipartUpload{bucket:"b",key:k,uploadID:id}
  }
  for _,v:=range []string{"slice","aggregate","bounded"}{
   b.Run(row.name+"/"+v,func(b *testing.B){
    b.ReportAllocs()
    for b.Loop(){
     switch v{
     case "slice":ma2439Out,_=s.ma2437SliceMultipartUploads("b","root/","/",row.marker,"",row.max)
     case "aggregate":ma2439Out,_=ma2437Group(s,"b","root/","/",row.marker,"",row.max)
     case "bounded":ma2439Out,_=ma2439Group(s,"b","root/","/",row.marker,"",row.max)
     }
    }
    ma2439Out=listMultipartUploadsPage{}
   })
  }
 }
}
