package main

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "strings"
 "testing"
)

func TestMA3421CanonicalIdentity(t *testing.T){
 for i:=0;i<256;i++ {
    sum:=sha256.Sum256([]byte(fmt.Sprint(i)))
    canon:=hex.EncodeToString(sum[:])
    for _,text:=range []string{canon,strings.ToUpper(canon),"",canon[:63],canon[:63]+"g",strings.Repeat("00",32)}{
       if got,want:=sameCanonicalSHAHex(sum,text),canon==text;got!=want {t.Fatalf("case %d canonical match differs",i)}
    }
 }
 t.Log("MA3421 exact: 1536 lowercase, mixed-case or malformed text comparisons")
}

func TestMA3421RealGraphs(t *testing.T){
 TestDF82GraphRepresentationRoots(t)
 TestDF82GraphAuthorityMatchesFullScan(t)
 TestDF104ScanSnapshotTables(t)
 t.Log("MA3421 exact: representation root equality and authority/full-scan oracles")
}

