package main

import (
 "bytes"
 "encoding/binary"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)
var ma3876Mode int

func TestMA3876IndexSort(t *testing.T){
 defer func(){ma3876Mode=0}()
 for _,n:=range []int{24,4096,65536}{
  for _,codec:=range []uint64{carIdxSorted,carIdxMultihash}{
   rows:=make([]carIndexRec,n)
   for i:=range rows{
    digest:=sha256Sum(binary.AppendUvarint(nil,uint64((i*19)%351)))
    k:=32
    if i%7==0{k=8};if i%11==0{k=24}
    mh:=uint64(0)
    if codec==carIdxMultihash{mh=uint64(i%7)}
    rows[i]=carIndexRec{mh:mh,offset:uint64((i*37)%607)*4096,digest:digest[:k]}
    if i>0&&i%41==0{rows[i]=rows[i-1]} // exact comparator ties
   }
   original:=slices.Clone(rows)
   ma3876Mode=0;want:=buildCARIndex(codec,rows)
   reps:=7;if testRace{reps=1}
   for round:=range reps{
    for i:=range 4{
     arm:=(i+round)%4;ma3876Mode=arm
     copyRows:=slices.Clone(rows)
     var x,y runtime.MemStats
     runtime.ReadMemStats(&x); start:=time.Now()
     got:=ma3876MaybeOwned(codec,copyRows)
     ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&y)
     if !bytes.Equal(got,want){t.Fatal("exact index changed")}
     eq:=func(a,b carIndexRec)bool{return a.mh==b.mh&&a.offset==b.offset&&bytes.Equal(a.digest,b.digest)}
     if !slices.EqualFunc(original,rows,eq)||arm&2==0&&!slices.EqualFunc(original,copyRows,eq){t.Fatal("unowned caller changed")}
     t.Logf("MA3876 sort n=%d codec=%x arm=%d round=%d ns=%d alloc=%d mallocs=%d",n,codec,arm,round,ns,y.TotalAlloc-x.TotalAlloc,y.Mallocs-x.Mallocs)
    }
   }
   t.Logf("MA3876 exact: codec %x and %d index records preserved",codec,n)
  }
 }
}

func TestMA3876PublicIndex(t *testing.T){
 defer func(){ma3876Mode=0}()
 for _,name:=range []string{"sample-v1.car","sample-wrapped-v2.car","sample-v2-indexless.car","sample-rw-bs-v2.car"}{
  t.Run(name,func(t *testing.T){
   raw,e:=os.ReadFile(filepath.Join(os.Getenv("MA3876_ASSETS"),name));mustOK(t,e)
   ma3876Mode=0
   p,e:=buildCAR(bytes.NewReader(raw),int64(len(raw)));mustOK(t,e)
   head,table,tail:=p.marshalParts();index:=p.indexBytesOrRebuilt()
   for arm:=1;arm<4;arm++{
    ma3876Mode=arm
    a,e:=buildCAR(bytes.NewReader(raw),int64(len(raw)));mustOK(t,e)
    h,b,z:=a.marshalParts()
    if !bytes.Equal(head,h)||!bytes.Equal(table,b)||!bytes.Equal(tail,z)||!bytes.Equal(index,a.indexBytesOrRebuilt()){t.Fatal("native CAR recipe or index bytes changed")}
   }
  })
 }
 t.Log("MA3876 exact: four public CAR analyses and index outputs")
}
