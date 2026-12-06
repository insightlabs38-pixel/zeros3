package main

import (
 "encoding/binary"
 "encoding/json"
 "encoding/hex"
 "slices"
 "fmt"
 "math/rand"
 "runtime"
 "testing"
 "time"
)
func rawRecipe105(row []recRef104)[]byte{
 var b []byte
 b=binary.AppendUvarint(b,uint64(len(row)))
 for _,v:=range row{b=append(b,v.sum[:]...);b=binary.AppendUvarint(b,uint64(v.size))}
 return b
}
func unpackRecipe105(t *testing.T,b []byte)[]recRef104{
 n,k:=binary.Uvarint(b);if k<=0||n>1<<19{t.Fatal("offline recipe length")}
 b=b[k:];row:=make([]recRef104,int(n))
 for i:=range row{
  if len(b)<32{t.Fatal("offline recipe digest length")}
  copy(row[i].sum[:],b[:32]);b=b[32:]
  m,k:=binary.Uvarint(b);if k<=0||m>cdcMaxChunkSize{t.Fatal("offline recipe chunk length")}
  row[i].size=uint32(m);b=b[k:]
 }
 if len(b)!=0{t.Fatal("offline recipe suffix")}
 return row
}

func TestLR105FairMaterialization(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 for _,shape:=range []string{"random","repeated","periodic","short"}{
  t.Run(shape,func(t *testing.T){
   s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
   if e=s.CreateBucket("references");e!=nil{t.Fatal(e)}
   id,e:=s.CreateMultipartUpload("references","object","text/plain",nil);if e!=nil{t.Fatal(e)}
   size:=int(13<<20)+611;if shape=="short"{size=515513}
   data:=make([]byte,size)
   if shape=="repeated"||shape=="periodic"{
    unit:=make([]byte,128<<10)
    _,_=rand.New(rand.NewSource(112321)).Read(unit)
    if shape=="periodic"{for i:=range unit{unit[i]=byte((i/79+i/1193)%13)}}
    for at:=0;at<len(data);{at+=copy(data[at:],unit)}
   }else{_,_=rand.New(rand.NewSource(111390)).Read(data)}
   if _,e=s.UploadPart("references","object",id,1,data);e!=nil{t.Fatal(e)}
   p,e:=s.ListParts("references","object",id);if e!=nil||len(p)!=1{t.Fatal(e)}
   reference:=[][]chunkRef{p[0].chunks}
   tuples:=copyRefs104(t,reference)
   raw,e:=json.Marshal(p[0].chunks);if e!=nil{t.Fatal(e)}
   dense:=rawRecipe105(tuples[0]);dictionary:=coded104(t,tuples,1)
   compareRefs104(t,[][]recRef104{unpackRecipe105(t,dense)},reference)
   compareRefs104(t,uncoded104(t,dictionary),reference)
   unique:=map[recRef104]bool{};for _,r:=range tuples[0]{unique[r]=true}
   for i,b:=range [][]byte{raw,dense,dictionary}{fmt.Printf("LR105RECORD %s %d %d %d %d %d\n",shape,len(tuples[0]),len(unique),i,len(b),compress104(t,b))}
   for rep:=range 10{
    for j:=range 3{
     mode:=(rep+j)%3
     runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
     now:=time.Now()
     for range 64{
      var refs []chunkRef
      switch mode {
      case 0:
       if e=json.Unmarshal(raw,&refs);e!=nil{t.Fatal(e)}
      case 1:
       bin:=unpackRecipe105(t,dense)
       refs=make([]chunkRef,len(bin))
       for i,v:=range bin{refs[i]=chunkRef{SHA256:hex.EncodeToString(v.sum[:]),Length:int64(v.size)}}
      case 2:
       bin:=uncoded104(t,dictionary)[0]
       refs=make([]chunkRef,len(bin))
       strings:=make(map[[32]byte]string,len(unique))
       for i,v:=range bin{
        d:=strings[v.sum];if d==""{d=hex.EncodeToString(v.sum[:]);strings[v.sum]=d}
        refs[i]=chunkRef{SHA256:d,Length:int64(v.size)}
       }
      }
      if !slices.Equal(refs,p[0].chunks){t.Fatal("materialized recipe changed")}
     }
     ns:=time.Since(now).Nanoseconds();runtime.ReadMemStats(&b)
     fmt.Printf("LR105FAIR %s %d %d %d %d\n",shape,rep,mode,ns,b.TotalAlloc-a.TotalAlloc)
    }
   }
  })
 }
}
