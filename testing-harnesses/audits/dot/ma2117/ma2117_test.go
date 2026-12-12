package main

import (
 "bytes"
 "os"
 "slices"
 "testing"
)

func ma2117Sequential(src []byte) []byte {
 for _,name:=range []string{"rgProducerSums","rgProducerSource"} {
  begin,end:=[]byte("// BEGIN "+name+"\n"),[]byte("\n// END "+name)
  if i:=bytes.Index(src,begin);i>=0 {
    if j:=bytes.Index(src[i:],end);j>=0 {
      src=append(slices.Clip(src[:i+len(begin)]),src[i+j:]...)
    }
  }
 }
 return src
}

func TestMA2117ProducerStampedSourceExact(t *testing.T) {
 s,e:=os.ReadFile("zeros3.go")
 if e!=nil{t.Fatal(e)}
 cases:=[][]byte{
    s,
    []byte("package main\nvar marker = `one ordinary marker`\n"),
    []byte("package main\n// BEGIN rgProducerSums\nvar a=1\n// END rgProducerSums\n"),
    []byte("package main\n// BEGIN rgProducerSource\nvar b=2\n// END rgProducerSource\n\n// BEGIN rgProducerSums\nvar a=1\n// END rgProducerSums\n"),
    []byte("package main\n// BEGIN rgProducerSource\nvar b=2\n// BEGIN rgProducerSums\nvar a=1\n// END rgProducerSums\n// END rgProducerSource\n"),
    []byte("package main\n// BEGIN rgProducerSource\nvar b=2\n// END rgProducerSource\n\n// BEGIN rgProducerSums\nvar a=1\n"),
 }
 for i,src:=range cases {
   before:=bytes.Clone(src)
   if want,got:=ma2117Sequential(src),rgSourceWithoutStamps(src);!bytes.Equal(want,got){t.Fatal("normalized bytes changed",i)}
   if !bytes.Equal(src,before){t.Fatal("source buffer mutated",i)}
 }
}
