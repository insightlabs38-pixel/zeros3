package main

import (
 "bytes"
 "encoding/binary"
 "fmt"
 "maps"
 "runtime"
 "slices"
 "testing"
 "time"
)

var ma3962Mode=1

func TestMA3962ProjectionHintDigest(t *testing.T){
 defer func(){ma3962Mode=1}()
 boundary:=[32]byte{6,33,91,1}
 for _,length:=range []int{0,48,128,192,256,1024,4096}{
  for _,raw:=range [][]byte{bytes.Repeat([]byte("s"),length),bytes.Repeat([]byte{0xf9},length)}{
   key:=string(raw);sum:=sha256Sum(raw)
   ma3962Mode=0;original:=projectionEntryDigest(boundary,key,sum)
   for _,m:=range []int{1,2}{ma3962Mode=m;if projectionEntryDigest(boundary,key,sum)!=original{t.Fatalf("digest mismatch len=%d",length)}}
  }
 }
 for _,width:=range []int{48,512,1024}{
  t.Run(fmt.Sprint(width),func(t *testing.T){
   rows:=make([]projectionRow,8192)
   if testRace{rows=rows[:1024]}
   ma3962Mode=0
   for i:=range rows{
      key:=fmt.Sprintf("%s/%06d",bytes.Repeat([]byte{'g'},width),i)
      rows[i]=newProjectionRow(boundary,key,sha256Sum([]byte(key)))
   }
   base,e:=newProjectionTree(boundary,rows);mustOK(t,e)
   ids:=slices.Sorted(maps.Keys(base.leaves))
   enc:=projectionAppendIDs(binary.AppendUvarint(nil,32),ids)
   peer:=&projectionCacheEntry{tree:base}
   want,e:=projectionQuery(peer,projectionHintsRequest,enc);mustOK(t,e)
   n:=7;if testRace{n=1}
   for round:=range n{
    for v:=range 3{
      m:=(round+v)%3;ma3962Mode=m
      var start,end runtime.MemStats
      runtime.ReadMemStats(&start)
      clock:=time.Now();got,e:=projectionQuery(peer,projectionHintsRequest,enc);ns:=time.Since(clock).Nanoseconds()
      runtime.ReadMemStats(&end)
      mustOK(t,e)
      if !bytes.Equal(got,want){t.Fatal("full digest wire differs")}
      for i:=0;i<len(rows);i+=53{
        a:=newProjectionRow(boundary,rows[i].key,rows[i].sum)
        if a.hint!=rows[i].hint||a.sum!=rows[i].sum||a.key!=rows[i].key{t.Fatal("short digest hint differs")}
      }
      t.Logf("MA3962 price key=%d rows=%d round=%d arm=%d ns=%d alloc=%d calls=%d wire=%d",width,len(rows),round,m,ns,end.TotalAlloc-start.TotalAlloc,end.Mallocs-start.Mallocs,len(got))
    }
   }
   t.Logf("MA3962 exact: canonical full and short hints for key width %d",width)
  })
 }
}
