package main

import (
 "bytes"
 "math/rand"
 "testing"
)

func TestMA889ExactSnappyPredictorEnds(t *testing.T) {
 lengths:=[]int{31,15,16,17,24,32,47,48,63,64,127,128,191,255,256,257,511,512,1023,1024,1031,2047,2048,4095,4096,8192,16383,16384,32768,65521,65535,65536,1,2,3,0}
 var stash ma889Scratch
 rng:=rand.New(rand.NewSource(99212))
 for _,n:=range lengths{for f:=range 4{
  b:=make([]byte,n)
  for i:=range b{switch f{case 0:b[i]=0;case 1:b[i]=byte(i%251);case 2:b[i]=byte(rng.Intn(16));case 3:b[i]=byte(rng.Intn(256))}}
  ma889Mode.Store(0)
  w14,w15,wcrc:=repSNEncodeCPP(b),repSNEncodeCPP15(b),repSNEncodeCPPCRC(15)(b)
  ma889Mode.Store(1)
  if !bytes.Equal(w14,repSNEncodeCPP(b))||!bytes.Equal(w15,repSNEncodeCPP15(b))||!bytes.Equal(wcrc,repSNEncodeCPPCRC(15)(b)) {t.Fatalf("input-view changed wire n=%d family=%d",n,f)}
  for _,mode:=range []int32{2,3}{
   ma889Mode.Store(mode)
   if !bytes.Equal(w14,ma889CPPReuse(b,14,&stash))||!bytes.Equal(w15,ma889CPPReuse(b,15,&stash)){t.Fatalf("scratch changed wire n=%d family=%d mode=%d",n,f,mode)}
  }
 }}
 ma889Mode.Store(0)
}
