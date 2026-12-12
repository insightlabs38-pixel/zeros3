package main

import (
 "cmp"
 "fmt"
 "slices"
 "sort"
 "strconv"
 "testing"
)

type ma2429Resident struct {
 s *Store
 bucket string
 rev uint64
 saved []*multipartUpload
 generations map[string]uint64 // held by s.mu
 seen map[string]uint64        // generation+1, held by s.mu
 busy bool
 afterCapture func()
}
func ma2429New(s *Store)*ma2429Resident{
 return &ma2429Resident{s:s,generations:make(map[string]uint64),seen:make(map[string]uint64)}
}
func (c *ma2429Resident) change(bucket,k string,u *multipartUpload){
 c.s.mu.Lock()
 defer c.s.mu.Unlock()
 if u==nil{delete(c.s.uploads,k)}else{c.s.uploads[k]=u}
 c.generations[bucket]++
 if c.bucket==bucket{c.saved=nil}
}
func (c *ma2429Resident) page(bucket,key,id string,limit int,twohit bool)(listMultipartUploadsPage,error){
 if limit<=0{return c.s.ListMultipartUploads(bucket,"","",key,id,limit)}
 if key==""{id=""}
 c.s.mu.Lock()
 if _,ok:=c.s.buckets[bucket];!ok{c.s.mu.Unlock();return listMultipartUploadsPage{},errNoSuchBucket}
 version:=c.generations[bucket]
 if c.saved!=nil&&c.bucket==bucket&&c.rev==version{
  rows:=c.saved
  c.s.mu.Unlock()
  return ma2429Slice(rows,key,id,limit),nil
 }
 if c.busy || twohit&&c.seen[bucket]!=version+1{
  c.seen[bucket]=version+1
  c.s.mu.Unlock()
  return c.s.ListMultipartUploads(bucket,"","",key,id,limit)
 }
 c.busy=true
 rows:=make([]*multipartUpload,0,min(len(c.s.uploads),65536))
 overflow:=false
 for _,u:=range c.s.uploads{
  if u.bucket!=bucket{continue}
  if len(rows)==65536{overflow=true;break}
  rows=append(rows,u)
 }
 c.s.mu.Unlock()
 if !overflow{
  if c.afterCapture!=nil{c.afterCapture()}
  slices.SortFunc(rows,func(a,b *multipartUpload)int {
   return cmp.Or(cmp.Compare(a.key,b.key),cmp.Compare(a.uploadID,b.uploadID))
  })
 }
 c.s.mu.Lock()
 if !overflow&&c.generations[bucket]==version{
  c.saved,c.bucket,c.rev=rows,bucket,version
 }
 c.busy=false
 c.s.mu.Unlock()
 if overflow{return c.s.ListMultipartUploads(bucket,"","",key,id,limit)}
 return ma2429Slice(rows,key,id,limit),nil
}
func ma2429Slice(rows []*multipartUpload,key,id string,limit int)(p listMultipartUploadsPage){
 i:=sort.Search(len(rows),func(i int)bool{return afterMultipartMarker(rows[i].key,rows[i].uploadID,key,id)})
 end:=min(len(rows),i+min(limit,len(rows)-i))
 p.uploads=slices.Clone(rows[i:end])
 if end<len(rows){
  p.truncated=true;u:=rows[end-1];p.nextKeyMarker,p.nextUploadIDMarker=u.key,u.uploadID
 }
 return
}
func ma2429Equal(g,w listMultipartUploadsPage)bool{
 return g.truncated==w.truncated&&g.nextKeyMarker==w.nextKeyMarker&&g.nextUploadIDMarker==w.nextUploadIDMarker&&slices.Equal(g.uploads,w.uploads)&&slices.Equal(g.commonPrefixes,w.commonPrefixes)
}

func TestMA2429ExactMultipartRosterRevision(t *testing.T){
 ma2417Modern.Store(true);defer ma2417Modern.Store(false)
 s:=ma2417Uploads(4096)
 for i:=0;i<10;i++{id:=fmt.Sprintf("special-%d",i);s.uploads[id]=&multipartUpload{uploadID:id,bucket:"b",key:"special/猫-&"}}
 c:=ma2429New(s)
 check:=func(bucket,key,id string,k int,twohit bool){
  got,ge:=c.page(bucket,key,id,k,twohit)
  want,we:=s.ListMultipartUploads(bucket,"","",key,id,k)
  if ge!=we||!ma2429Equal(got,want){t.Fatalf("page mismatch bucket=%s key=%s id=%s page=%d",bucket,key,id,k)}
 }
 for _,mode:=range []bool{true,false}{
  for _,cursor:=range [][2]string{{"","unused"},{"special/猫-&",""},{"special/猫-&","special-3"},{"zzzz",""},{"account-01/00500/file","00000500"}}{
   for _,limit:=range []int{0,1,17,1000}{check("b",cursor[0],cursor[1],limit,mode)}
  }
 }
 check("absent","","",1,false)
 c.change("b","special-1",nil)
 before,err:=s.ListMultipartUploads("b","","","special/猫-&","",1000);mustOK(t,err)
 c.afterCapture=func(){c.change("b","special-z",&multipartUpload{bucket:"b",key:"special/猫-zz",uploadID:"special-z"})}
 seen,err:=c.page("b","special/猫-&","",1000,false);mustOK(t,err)
 if !ma2429Equal(seen,before)||c.saved!=nil{t.Fatal("snapshot cut or generation gate differs")}
 c.afterCapture=nil;check("b","special/猫-&","",1000,false)
 copyPage,err:=c.page("b","","",8,false);mustOK(t,err)
 copyPage.uploads[0]=nil // the returned slice must not mutate the resident order
 check("b","","",8,false)
}

var ma2429Sink listMultipartUploadsPage

func BenchmarkMA2429(b *testing.B){
 ma2417Modern.Store(true);defer ma2417Modern.Store(false)
 for _,n:=range []int{4096,32768}{
  for _,lane:=range []string{"first","walk","local-churn","other-churn"}{
   for _,mode:=range []string{"stock","revision","twohit"}{
    b.Run(fmt.Sprintf("%d/%s/%s",n,lane,mode),func(b *testing.B){
     s:=ma2417Uploads(n);const mut="__mutation"
     var records [2]*multipartUpload
     change:="b";if lane=="other-churn"{change="other"}
     for i:=range 2{records[i]=&multipartUpload{bucket:change,key:"z-"+strconv.Itoa(i),uploadID:mut}}
     b.ReportAllocs()
     for b.Loop(){
      c:=ma2429New(s)
      key,id:="",""
      repeats:=16
      if lane=="first"{repeats=1}
      if lane=="local-churn"||lane=="other-churn"{repeats=6}
      for j:=range repeats{
       if lane=="local-churn"||lane=="other-churn"{c.change(change,mut,records[j%2])}
       var p listMultipartUploadsPage;var e error
       if mode=="stock"{p,e=s.ListMultipartUploads("b","","",key,id,256)}else{p,e=c.page("b",key,id,256,mode=="twohit")}
       if e!=nil{b.Fatal(e)}
       ma2429Sink=p
       key,id=p.nextKeyMarker,p.nextUploadIDMarker
      }
     }
     ma2429Sink=listMultipartUploadsPage{}
    })
   }
  }
 }
}
