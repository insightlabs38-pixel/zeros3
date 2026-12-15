package main

import (
 "bytes"
 "encoding/binary"
 "fmt"
 "maps"
 "slices"
 "testing"
)

func TestMA3974ProjectionPreimage(t *testing.T){
 boundary:=[32]byte{7,5,2}
 stock:=func(k string,sum [32]byte)[32]byte{
    b:=append([]byte("zeros3/projection/entry/v1\x00"),boundary[:]...)
    b=appendManifestString(b,k)
    return sha256Sum(append(b,sum[:]...))
 }
 for _,length:=range []int{0,1,95,127,128,154,155,156,157,160,163,164,165,166,191,255,256,512,1024,4096}{
  for _,ch:=range []byte{0,0x7f,0x81,0xff}{
    k:=string(bytes.Repeat([]byte{ch},length))
    digest:=sha256Sum([]byte(k))
    if projectionEntryDigest(boundary,k,digest)!=stock(k,digest){t.Fatalf("changed preimage for length %d",length)}
  }
 }
 rows:=make([]projectionRow,4096)
 for i:=range rows{
   key:=fmt.Sprintf("segment/%07d.data",i);hash:=sha256Sum([]byte(key))
   rows[i]=newProjectionRow(boundary,key,hash)
   old:=stock(key,hash)
   if rows[i].hint!=binary.BigEndian.Uint32(old[:4]){t.Fatal("short hint changed")}
 }
 tree,e:=newProjectionTree(boundary,rows);mustOK(t,e)
 ids:=slices.Sorted(maps.Keys(tree.leaves))
 enc:=projectionAppendIDs(binary.AppendUvarint(nil,32),ids)
 got,e:=projectionQuery(&projectionCacheEntry{tree:tree},projectionHintsRequest,enc);mustOK(t,e)
 var want []byte
 for _,id:=range ids{
   group:=tree.leaves[id];want=binary.AppendUvarint(want,uint64(len(group)))
   for _,row:=range group{d:=stock(row.key,row.sum);want=append(want,d[:]...)}
 }
 if !bytes.Equal(want,got){t.Fatal("native full hint wire changed")}
 t.Log("MA3974 exact: preimage bytes and both native hint widths")
}
