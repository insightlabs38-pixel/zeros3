package main

import (
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "os"
 "path/filepath"
 "slices"
 "testing"
)

func ma2441Refs(n int)([]chunkRef,int64){
 refs:=make([]chunkRef,n)
 var total int64
 var b [8]byte
 for i:=range n{
  binary.LittleEndian.PutUint64(b[:],uint64(i))
  d:=sha256.Sum256(b[:]);z:=int64(cdcMinChunkSize+i%1000)
  refs[i]=chunkRef{SHA256:hex.EncodeToString(d[:]),Length:z}
  total+=z
 }
 return refs,total
}
func ma2441Store(t testing.TB)*Store{
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 s,err:=openStoreWithFeatures(t.TempDir(),true,true,false,false,false,storeResearch{binary:true,multipartPages:true})
 if err!=nil{t.Fatal(err)}
 t.Cleanup(func(){if e:=s.Close();e!=nil{t.Error(e)}})
 return s
}
func TestMA2441MultipartPageBufferBytes(t *testing.T){
 stores:=[]*Store{ma2441Store(t),ma2441Store(t),ma2441Store(t)}
 w:=[]func([]chunkRef,int64)(string,error){stores[0].writeJournalPartPages,stores[1].ma2441WriteReserve,stores[2].ma2441WriteCompare}
 for _,p:=range []int{128,1023,1024,1025,8195}{
  refs,n:=ma2441Refs(p)
  want,e:=w[0](refs,n);mustOK(t,e)
  for i,put:=range w{
   s:=stores[i]
   for repeat:=range 2 {
    rid,err:=put(refs,n);mustOK(t,err)
    if rid!=want{t.Fatal("root digest changed",p,i,repeat)}
    got,err:=s.multipartPageRefs(rid,nil,n);mustOK(t,err)
    if !slices.Equal(got,refs){t.Fatal("decoded native page rows differ",p,i,repeat)}
   }
   ents,err:=os.ReadDir(filepath.Join(s.root,"journal",journalPartPagesDir));mustOK(t,err)
   originals,err:=os.ReadDir(filepath.Join(stores[0].root,"journal",journalPartPagesDir));mustOK(t,err)
   if len(ents)!=len(originals){t.Fatal("leaf/index file count changed")}
   for j,x:=range ents {if x.Name()!=originals[j].Name(){t.Fatal("leaf/index digest filename changed")}}
  }
 }
}
func BenchmarkMA2441(b *testing.B){
 for _,n:=range []int{128,1024,8195,32777}{
  refs,z:=ma2441Refs(n)
  for _,mode:=range []string{"stock","reserve","compare"}{
   b.Run(fmt.Sprintf("%d/%s",n,mode),func(b *testing.B){
    s:=ma2441Store(b)
    want,e:=s.writeJournalPartPages(refs,z);if e!=nil{b.Fatal(e)}
    f:=s.writeJournalPartPages
    if mode=="reserve"{f=s.ma2441WriteReserve}else if mode=="compare"{f=s.ma2441WriteCompare}
    b.ReportAllocs()
    for b.Loop(){g,e:=f(refs,z);if e!=nil||g!=want{b.Fatal(e,g,want)}}
   })
  }
 }
}
