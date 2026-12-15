package main

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "strings"
 "testing"
)

func TestMA3417CanonicalIdentity(t *testing.T){
 for i:=0;i<256;i++ {
    sum:=sha256.Sum256([]byte(fmt.Sprint(i)))
    canon:=hex.EncodeToString(sum[:])
    for _,text:=range []string{canon,strings.ToUpper(canon),"",canon[:63],canon[:63]+"g",strings.Repeat("00",32)}{
       if got,want:=ma3417LowerHexEqual(sum,text),canon==text;got!=want {t.Fatalf("case %d canonical match differs",i)}
    }
 }
 t.Log("MA3417 exact: 1536 lowercase, mixed-case or malformed text comparisons")
}

func TestMA3417RealGraphs(t *testing.T){
 ma3417StackHex.Store(true);defer ma3417StackHex.Store(false)
 TestDF82GraphRepresentationRoots(t)
 TestDF82GraphAuthorityMatchesFullScan(t)
 TestDF104ScanSnapshotTables(t)
 t.Log("MA3417 exact: representation root equality and authority/full-scan oracles")
}

var ma3417Bool bool
func BenchmarkMA3417GraphIdentity(b *testing.B){
 sums:=make([][32]byte,128);text:=make([]string,len(sums))
 for i:=range sums {
     sums[i]=sha256.Sum256([]byte(fmt.Sprint(i)))
     text[i]=hex.EncodeToString(sums[i][:])
 }
 for _,mode:=range []bool{false,true}{
    b.Run(fmt.Sprintf("stack%t",mode),func(b *testing.B){
      b.ReportAllocs()
      mask:=0
      for i:=range b.N{
          j:=i&127
          var same bool
          if mode {same=ma3417LowerHexEqual(sums[j],text[j])}else{same=hex.EncodeToString(sums[j][:])==text[j]}
          if same{mask++}
      }
      ma3417Bool=mask==b.N
    })
 }
}
