package main

import (
 "errors"
 "fmt"
 "math/rand"
 "os"
 "testing"
)

func TestMA163PackedErrorOrderAndWindowBound(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 const bucket="proof-list"
 if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 for i,j:=range rand.New(rand.NewSource(903)).Perm(520){
  k:=fmt.Sprintf("object/%05d",j)
  if _,e=s.PutObject(bucket,k,[]byte(k),"text/plain",nil);e!=nil{t.Fatal(e)}
  if (i+1)%32==0{s.sealSegments()}
 }
 s.sealSegments()
 pg,e:=s.ListObjectsV2(bucket,"object/","","",1000);if e!=nil||len(pg.contents)!=520{t.Fatal(e,len(pg.contents))}
 if !listMetadataGroup163(s,pg.contents[:256]){t.Fatal("fixture did not select grouping")}
 st:=s.packSnap()
 corrupt:=map[int32]bool{}
 for _,idx:=range []int{9,23,57}{
  loc,ok:=st.lookup(pg.contents[idx].entry.manifestSHA256);if !ok{t.Fatal("manifest not packed")}
  if !corrupt[loc.pack]{
   if e=os.Remove(st.packs[loc.pack].path);e!=nil{t.Fatal(e)}
   corrupt[loc.pack]=true
  }
 }
 var want error
 var first int
 for i,row:=range pg.contents{
  if _,err:=s.manifestCreatedAt(row.entry,nil);err!=nil{want,first=err,i;break}
 }
 if !errors.Is(want,errManifestUnavailable)||first>=256{t.Fatalf("expected unavailable manifest in first window: %d %v",first,want)}
 dst:=make([]xmlContent,len(pg.contents))
 got:=s.renderListContents163(dst,pg.contents,func(x string)string{return x})
 if got==nil||got.Error()!=want.Error(){t.Fatalf("logical error: got %v, want %v",got,want)}
 for i,v:=range dst[256:]{if v.Key!=""{t.Fatalf("rendered beyond failed window at %d",i+256)}}
}
