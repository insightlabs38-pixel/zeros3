package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "slices"
 "testing"
)

func TestMA1987RemoteTailBoundedExact(t *testing.T){
 for _,bodySize:=range []int{163841,(2<<20)+7,(4<<20)+253}{
  members:=[]remoteBundleMember{
   {ID:fmt.Sprintf("%064x",1),Offset:0,Size:int64(bodySize/3)},
   {ID:fmt.Sprintf("%064x",2),Offset:int64(bodySize/3),Size:int64(bodySize-bodySize/3)},
  }
  body:=make([]byte,bodySize)
  for i:=range body{body[i]=byte(i*73+(i>>15))}
  tr,e:=json.Marshal(remoteBundleTrailer{Members:members});if e!=nil{t.Fatal(e)}
  body=append(body,tr...)
  body=binary.LittleEndian.AppendUint64(body,uint64(len(tr)))
  body=append(body,remoteBundleMagic...)
  for _,chunk:=range []int{1,4096,32768,(1<<20)+271,len(body)}{
   h:=sha256.New()
   w:=tailWriter{h:h,limit:min(1<<20,len(body))}
   if w.ring!=nil{t.Fatal("should be lazy")}
   for p:=0;p<len(body);{
    part:=body[p:min(p+chunk,len(body))]
    n,e:=w.Write(part)
    if e!=nil||n!=len(part){t.Fatalf("write %d %v",n,e)}
    p+=n
   }
   full:=sha256.Sum256(body)
   if cap(w.ring)>1<<20||w.kept!=min(1<<20,len(body))||!bytes.Equal(h.Sum(nil),full[:]){
    t.Fatal("bad ring budget or logical SHA-256")
   }
   for _,skip:=range []int{0,1,8,16,137,8191}{
    for _,n:=range []int{0,3,16,101,1024,w.kept-skip}{
     end:=len(body)-skip
     if !bytes.Equal(w.suffix(n,skip),body[end-n:end]){
      t.Fatalf("suffix size %d skip %d chunk %d",n,skip,chunk)
     }
    }
   }
   footer:=w.suffix(16,0)
   n:=int(binary.LittleEndian.Uint64(footer[:8]))
   var got remoteBundleTrailer
   if string(footer[8:])!=remoteBundleMagic||n!=len(tr)||json.Unmarshal(w.suffix(n,16),&got)!=nil||!slices.Equal(members,got.Members){
    t.Fatal("bundle trailer parity")
   }
  }
 }
}
