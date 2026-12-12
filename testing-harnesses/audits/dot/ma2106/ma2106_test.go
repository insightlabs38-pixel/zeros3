package main

import (
 "crypto/sha256"
 "encoding/binary"
 "testing"
)

func TestMA2106BoundedLazyHistories(t *testing.T) {
 c:=newXDProgCache(16<<20)
 if c.gq!=nil || c.nq!=nil { t.Fatal("constructor allocated a history ring") }
 c.purge()
 c.dropTagged(nil,0)
 if c.gq!=nil || c.nq!=nil {t.Fatal("purging unused histories allocated a ring")}
 for pass:=0;pass<2;pass++ {
  for i:=0;i<xdProgGhostKeys+71;i++ {
    sha:=sha256.Sum256(binary.AppendUvarint(nil,uint64(i)))
    key:=xdProgKey{prog:sha}
    if c.continues(sha,11,12)||!c.continues(sha,12,13) {t.Fatal("changed first/continuation state",pass,i)}
    p,e:=c.load(key,false,func()(*xdProg,error){t.Fatal("unique key was not first-sighted");return nil,nil})
    if p!=nil||e!=nil {t.Fatal("unexpected compiled program",e)}
    if i==0 && (countBlocks(c.gq)!=1 || countBlocks(c.nq)!=1) && pass==0 {t.Fatal("first touches allocate only first blocks")}
  }
  if len(c.ghost)!=xdProgGhostKeys||len(c.next)!=xdProgScanKeys {t.Fatal("ring caps or eviction changed")}
  if c.gi!=71 || c.ni!=71 {t.Fatal("FIFO rollover cursor",c.gi,c.ni)}
  if countBlocks(c.gq)!=xdProgGhostKeys/xdProgGhostBlock || countBlocks(c.nq)!=xdProgScanKeys/xdProgScanBlock { t.Fatal("fully traversed exact block counts")}
  c.dropTagged(nil,0)
  if len(c.ghost)!=0||len(c.next)!=0||c.gi!=0||c.ni!=0 {t.Fatal("tag purge did not reset histories")}
  for _,b:=range c.gq { for _,k:=range b { if k!=(xdProgKey{}) {t.Fatal("old ghost slot")} } }
  for _,b:=range c.nq { for _,k:=range b { if k!=([32]byte{}) {t.Fatal("old scan slot")} } }
 }
}

func countBlocks[T any](blocks []*T) int {
 n:=0
 for _,b:=range blocks {if b!=nil {n++}}
 return n
}
