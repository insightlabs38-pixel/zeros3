package main

import (
 "encoding/binary"
 "testing"
)
func TestMA3906Width(t *testing.T){
 var b [10]byte
 for k:=range 64{
  p:=uint64(1)<<k
  for _,u:=range []uint64{p-1,p,p+1,^uint64(0)}{
   if carUvarintWidth(u)!=binary.PutUvarint(b[:],u){t.Fatalf("width differs for %d",u)}
  }
 }
 t.Log("MA3906 exact: width boundaries through MaxUint64")
}
