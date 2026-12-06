package main

import (
 "bytes"
 "encoding/binary"
 "math/rand"
 "testing"
)

func TestLR99SuffixComparison(t *testing.T) {
 rng:=rand.New(rand.NewSource(98132))
 for i:=0;i<80000;i++ {
  old:=make([]byte,rng.Intn(180))
  _,_=rng.Read(old)
  shared:=rng.Intn(len(old)+1)
  if i%17==0 {shared=0}
  a:=make([]byte, rng.Intn(86))
  _,_=rng.Read(a)
  if i%4==0 {
   tail:=old[shared:]
   a=append(a[:0],tail...)
   if len(a)>0 && i%8==0 {a[len(a)-1]^=1}
  }
  wantKey:=append(bytes.Clone(old[:shared]),a...)
  raw:=binary.AppendUvarint(nil,uint64(shared))
  raw=binary.AppendUvarint(raw,uint64(len(a)))
  raw=binary.AppendUvarint(raw,3)
  raw=append(raw,a...)
  raw=append(raw,1,2,3)
  restart:=i%17==0
  compare:=i%23!=0
  size,g,v,prefix,err:=rowOrdered99(nsPage{rows:raw},0,bytes.Clone(old),restart,compare)
  valid:=!compare||bytes.Compare(old,wantKey)<0
  if (err==nil)!=valid {t.Fatalf("order mismatch at %d",i)}
  if valid && (size!=len(raw)||!bytes.Equal(g,wantKey)||!bytes.Equal(v,[]byte{1,2,3})||prefix!=shared){t.Fatalf("decode mismatch at %d",i)}
 }
}
