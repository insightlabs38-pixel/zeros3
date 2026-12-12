package main

import (
 "bytes"
 "encoding/xml"
 "fmt"
 "testing"
 "time"
)

func ma2427PartsStock(r listPartsResult, p listPartsPage)[]byte{
 for _,v:=range p.parts {
  r.Part=append(r.Part,partXML{PartNumber:v.partNumber,LastModified:iso8601(v.uploadedAt),ETag:`"`+v.etag+`"`,Size:v.size})
 }
 return r.appendXML(make([]byte,0,512))
}
func ma2427PartsDirect(r listPartsResult,p listPartsPage,hint bool)[]byte{
 cap:=512
 if hint{cap=max(cap,256+len(p.parts)*144)}
 b:=r.ma2427PartsHeader(make([]byte,0,cap))
 for _,v:=range p.parts{
  b=append(b,"<Part>"...)
  b=xmlAppendInt(b,"PartNumber",int64(v.partNumber))
  b=append(b,"<LastModified>"...)
  b=appendISO8601(b,v.uploadedAt)
  b=append(b,"</LastModified>"...)
  b=xmlAppendETag(b,v.etag)
  b=xmlAppendInt(b,"Size",v.size)
  b=append(b,"</Part>"...)
 }
 return append(b,"</ListPartsResult>"...)
}
func ma2427UploadsStock(r listMultipartUploadsResult,p listMultipartUploadsPage)[]byte{
 for _,v:=range p.uploads{r.Upload=append(r.Upload,uploadXML{Key:v.key,UploadId:v.uploadID,Initiated:iso8601(v.createdAt)})}
 for _,v:=range p.commonPrefixes{r.CommonPrefixes=append(r.CommonPrefixes,xmlCommonPrefix{Prefix:v})}
 return r.appendXML(make([]byte,0,512))
}
func ma2427UploadsDirect(r listMultipartUploadsResult,p listMultipartUploadsPage,hint bool)[]byte{
 cap:=512
 if hint{cap=max(cap,256+len(p.uploads)*144+len(p.commonPrefixes)*72)}
 b:=r.ma2427UploadsHeader(make([]byte,0,cap))
 for _,v:=range p.uploads{
  b=append(b,"<Upload>"...)
  b=xmlAppendElem(b,"Key",v.key);b=xmlAppendElem(b,"UploadId",v.uploadID)
  b=append(b,"<Initiated>"...);b=appendISO8601(b,v.createdAt);b=append(b,"</Initiated></Upload>"...)
 }
 for _,v:=range p.commonPrefixes{
  b=append(b,"<CommonPrefixes>"...);b=xmlAppendElem(b,"Prefix",v);b=append(b,"</CommonPrefixes>"...)
 }
 return append(b,"</ListMultipartUploadsResult>"...)
}
func ma2427Fixture(n int,special bool)(listPartsResult,listPartsPage,listMultipartUploadsResult,listMultipartUploadsPage){
 key:="dir/file";frag:="leaf"
 if special{key="dir/猫<&>\"'\n\t\r\xff/key";frag="🐕<>&\"'\x00"}
 pr:=listPartsResult{Bucket:"b",Key:key,UploadId:"id/&",PartNumberMarker:63,NextPartNumberMarker:63+n,MaxParts:1000,IsTruncated:n!=0}
 ur:=listMultipartUploadsResult{Bucket:"b",KeyMarker:key,UploadIdMarker:"id0",NextKeyMarker:key,NextUploadIdMarker:"id1",Prefix:"dir/",Delimiter:"/",MaxUploads:1000,IsTruncated:n!=0}
 var pp listPartsPage;var up listMultipartUploadsPage
 for i:=range n{
  ts:=time.Date(2025,1,30,21,9,55,8376712,time.FixedZone("gmt+",3720)).Add(time.Duration(i)*time.Second)
  if special&&i%7==0{ts=time.Date(10028,8,11,22,17,7,999991927,time.UTC)}
  if special&&i%7==1{ts=time.Date(-432,8,11,22,17,7,999991927,time.UTC)}
  pp.parts=append(pp.parts,&multipartPart{partNumber:64+i,uploadedAt:ts,etag:fmt.Sprintf("%032x%s",i,frag),size:int64(i)*10003})
  if i%8==3{up.commonPrefixes=append(up.commonPrefixes,fmt.Sprintf("%s/%d/",frag,i))} else {
   up.uploads=append(up.uploads,&multipartUpload{key:fmt.Sprintf("%s/%s-%d",key,frag,i),uploadID:fmt.Sprintf("up-%023x",i),createdAt:ts})
  }
 }
 return pr,pp,ur,up
}

func TestMA2427RawMultipartListXML(t *testing.T){
 for _,n:=range []int{0,1,16,1000} {
  for _,special:=range []bool{false,true}{
   r,p,u,q:=ma2427Fixture(n,special)
   sp,su:=ma2427PartsStock(r,p),ma2427UploadsStock(u,q)
   for _,hint:=range []bool{false,true}{
    a,b:=ma2427PartsDirect(r,p,hint),ma2427UploadsDirect(u,q,hint)
    if !bytes.Equal(a,sp)||!bytes.Equal(b,su){t.Fatal("exact raw XML changed",n,special,hint)}
    var rp listPartsResult;var ru listMultipartUploadsResult
    if err:=xml.Unmarshal(a,&rp);err!=nil{t.Fatal(err)}
    if err:=xml.Unmarshal(b,&ru);err!=nil{t.Fatal(err)}
    if len(rp.Part)!=len(p.parts)||len(ru.Upload)!=len(q.uploads)||len(ru.CommonPrefixes)!=len(q.commonPrefixes){t.Fatal("decoded count changed")}
   }
  }
 }
}
var ma2427Body []byte

func BenchmarkMA2427(b *testing.B){
 for _,n:=range []int{16,1000}{
  for _,special:=range []bool{false,true}{
   r,p,u,q:=ma2427Fixture(n,special)
   for _,parts:=range []bool{false,true}{
    for _,mode:=range []string{"stock","direct","hint"}{
     b.Run(fmt.Sprintf("%d/escaped=%t/parts=%t/%s",n,special,parts,mode),func(b *testing.B){
      b.ReportAllocs()
      for b.Loop(){
       if parts {
        if mode=="stock"{ma2427Body=ma2427PartsStock(r,p)}else{ma2427Body=ma2427PartsDirect(r,p,mode=="hint")}
       } else if mode=="stock"{ma2427Body=ma2427UploadsStock(u,q)}else{ma2427Body=ma2427UploadsDirect(u,q,mode=="hint")}
      }
      ma2427Body=nil
     })
    }
   }
  }
 }
}
