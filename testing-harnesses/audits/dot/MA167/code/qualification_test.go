package main

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "os"
 "path/filepath"
 "slices"
 "testing"
)
func refs167(n int,tag string)([]chunkRef,int64){
 out:=make([]chunkRef,n)
 var total int64
 for i:=range out{
  h:=sha256.Sum256([]byte(fmt.Sprintf("%s-%d",tag,i)))
  l:=int64(32000+i%4001)
  total+=l
  out[i]=chunkRef{SHA256:hex.EncodeToString(h[:]),Length:l}
 }
 return out,total
}
func TestMA167CachedDecodeRechecksCurrentLeaf(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 for _,mode:=range []uint32{1}{
  t.Run(fmt.Sprint(mode),func(t *testing.T){
   s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
   if e=s.enableMultipartPages();e!=nil{t.Fatal(e)}
   one,n:=refs167(259,"one")
   two,m:=refs167(1203,"two")
   r,e:=s.writeJournalPartPages(one,n);if e!=nil{t.Fatal(e)}
   r2,e:=s.writeJournalPartPages(two,m);if e!=nil{t.Fatal(e)}
   s.replayIn=&strIntern{m:map[string]string{}}
   defer func(){s.replayIn=nil}()
   got,e:=s.multipartPageRefs(r,nil,n);if e!=nil||!slices.Equal(got,one){t.Fatal("first recipe",e)}
   second,e:=s.multipartPageRefs(r2,nil,m);if e!=nil||!slices.Equal(second,two){t.Fatal("multi-leaf recipe",e)}
   again,e:=s.multipartPageRefs(r,nil,n);if e!=nil||!slices.Equal(again,one){t.Fatal("reused recipe",e)}
   if !slices.Equal(got,one)||!slices.Equal(second,two){t.Fatal("scratch invalidated previously decoded refs")}
   if _,e=s.multipartPageRefs(r2,nil,m);e!=nil{t.Fatal(e)}
   dir:=filepath.Join(s.root,"journal",journalPartPagesDir)
   b,e:=os.ReadFile(filepath.Join(dir,r));if e!=nil{t.Fatal(e)}
   _,_,rows,e:=decodeJournalPartPage(b);if e!=nil{t.Fatal(e)}
   child:=hex.EncodeToString(rows[:sha256.Size])
   if e=os.Remove(filepath.Join(dir,child));e!=nil{t.Fatal(e)}
   if _,e=s.multipartPageRefs(r,nil,n);!os.IsNotExist(e){t.Fatalf("rotated cached recipe should still validate its leaf: %v",e)}
  })
 }
}

func TestMA167BoundedExactDecodeWitness(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 if e=s.enableMultipartPages();e!=nil{t.Fatal(e)}
 s.replayIn=&strIntern{m:map[string]string{}}
 defer func(){s.replayIn=nil}()
 for i:=0;i<24;i++{
  want,n:=refs167(901,fmt.Sprintf("cap-%d",i))
  key,e:=s.writeJournalPartPages(want,n);if e!=nil{t.Fatal(e)}
  got,e:=s.multipartPageRefs(key,nil,n);if e!=nil||!slices.Equal(want,got){t.Fatal("bounded witness changed result",e)}
  count:=0
  for _,w:=range s.replayIn.partWitness167{count+=len(w.refs)}
  if count!=s.replayIn.partWitnessRefs167||count>12288||len(s.replayIn.partWitness167)>48{t.Fatal("witness budget exceeded")}
 }
}
