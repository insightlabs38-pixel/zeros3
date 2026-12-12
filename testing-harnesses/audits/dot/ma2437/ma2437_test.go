package main

import (
 "cmp"
 "fmt"
 "math/rand"
 "slices"
 "strings"
 "testing"
)

type ma2437Unit struct{k string;u *multipartUpload;group bool}

func ma2437Group(s *Store,bucket,prefix,delim,key,id string,limit int)(p listMultipartUploadsPage,e error){
 if delim==""{return s.ma2437SliceMultipartUploads(bucket,prefix,delim,key,id,limit)}
 if key==""{id=""}
 s.mu.Lock()
 if _,ok:=s.buckets[bucket];!ok{s.mu.Unlock();return p,errNoSuchBucket}
 if limit<=0{s.mu.Unlock();return p,nil}
 var rows []*multipartUpload
 for _,u:=range s.uploads {
  if u.bucket==bucket&&strings.HasPrefix(u.key,prefix)&&afterMultipartMarker(u.key,u.uploadID,key,id){rows=append(rows,u)}
 }
 s.mu.Unlock()
 groups:=map[string]*multipartUpload{}
 var units []ma2437Unit
 for _,u:=range rows{
  idx:=strings.Index(u.key[len(prefix):],delim)
  if idx<0{units=append(units,ma2437Unit{u.key,u,false});continue}
  cp:=u.key[:len(prefix)+idx+len(delim)]
  if cp<=key{continue}
  v:=groups[cp]
  if v==nil||cmp.Or(cmp.Compare(u.key,v.key),cmp.Compare(u.uploadID,v.uploadID))>0{groups[cp]=u}
 }
 for k,u:=range groups{units=append(units,ma2437Unit{k,u,true})}
 slices.SortFunc(units,func(a,b ma2437Unit)int{
  return cmp.Or(cmp.Compare(a.k,b.k),cmp.Compare(a.u.uploadID,b.u.uploadID))
 })
 if len(units)>limit{
  p.truncated=true
  v:=units[limit-1].u
  p.nextKeyMarker,p.nextUploadIDMarker=v.key,v.uploadID
  units=units[:limit]
 }
 for _,v:=range units{
  if v.group{p.commonPrefixes=append(p.commonPrefixes,v.k)}else{p.uploads=append(p.uploads,v.u)}
 }
 return
}

func ma2437Exact(a,b listMultipartUploadsPage)bool{
 return a.truncated==b.truncated&&a.nextKeyMarker==b.nextKeyMarker&&a.nextUploadIDMarker==b.nextUploadIDMarker&&slices.Equal(a.uploads,b.uploads)&&slices.Equal(a.commonPrefixes,b.commonPrefixes)
}

func TestMA2437GroupedMultipartVariants(t *testing.T){
 ma2417Modern.Store(true);defer ma2417Modern.Store(false)
 rng:=rand.New(rand.NewSource(2437))
 for _,d:=range []string{"/","::","猫☀",""}{
  s:=ma2417Uploads(0)
  markers:=[]string{"","root","root/","root/---","zzzz"}
  for i:=range 329{
   id:=fmt.Sprintf("id-%05d",i)
   key:=fmt.Sprintf("root/%02d%s%03d",rng.Intn(19),d,rng.Intn(9))
   if i%13==0{key=fmt.Sprintf("root/plain-%05d",i)}
   if i%9==0{key=fmt.Sprintf("outside/%05d",i)}
   u:=&multipartUpload{bucket:"b",key:key,uploadID:id};s.uploads[id]=u
   if i%7==0{markers=append(markers,key)}
  }
  for _,k:=range markers{
   for _,prefix:=range []string{"","root/","root/0","low"}{
    for _,label:=range []string{"","id-00111"}{
     for _,limit:=range []int{1,5,16,1000}{
      a,e:=s.ListMultipartUploads("b",prefix,d,k,label,limit);mustOK(t,e)
      b,e:=s.ma2437SliceMultipartUploads("b",prefix,d,k,label,limit);mustOK(t,e)
      c,e:=ma2437Group(s,"b",prefix,d,k,label,limit);mustOK(t,e)
      if !ma2437Exact(a,b)||!ma2437Exact(a,c){t.Fatalf("group/cursor drift prefix=%q delimiter=%q marker=%q id=%q limit=%d",prefix,d,k,label,limit)}
     }
    }
   }
  }
 }
}

var ma2437Sink listMultipartUploadsPage
func BenchmarkMA2437(b *testing.B){
 ma2417Modern.Store(true);defer ma2417Modern.Store(false)
 for _,f:=range []struct{name string; n,groups int;marker string;max int}{{"tiny",96,8,"",16},{"dense-first",32768,16,"",8},{"dense-late",32768,64,"root/00048/00048",32},{"singleton-first",32768,32768,"",1000},{"mixed-first",16384,1024,"",256},{"mixed-late",16384,1024,"root/00870/00870",256},{"empty-prefix",16384,256,"",256},{"flat-control",16384,256,"",256}}{
  s:=ma2417Uploads(0)
  for i:=range f.n{
   id:=fmt.Sprintf("%09d",i)
   key:=fmt.Sprintf("root/%05d/%05d",i%f.groups,i)
   if strings.HasPrefix(f.name,"mixed")&&i%4==0{key=fmt.Sprintf("root/%05d-flat",i)}
   s.uploads[id]=&multipartUpload{bucket:"b",key:key,uploadID:id}
  }
  prefix,delim:="root/","/"
  if f.name=="empty-prefix"{prefix=""}
  if f.name=="flat-control"{delim=""}
  for _,m:=range []string{"stock","slice","aggregate"}{
   b.Run(f.name+"/"+m,func(b *testing.B){
    b.ReportAllocs()
    for b.Loop(){
     switch m{
     case "stock":ma2437Sink,_=s.ListMultipartUploads("b",prefix,delim,f.marker,"",f.max)
     case "slice":ma2437Sink,_=s.ma2437SliceMultipartUploads("b",prefix,delim,f.marker,"",f.max)
     case "aggregate":ma2437Sink,_=ma2437Group(s,"b",prefix,delim,f.marker,"",f.max)
     }
    }
    ma2437Sink=listMultipartUploadsPage{}
   })
  }
 }
}
