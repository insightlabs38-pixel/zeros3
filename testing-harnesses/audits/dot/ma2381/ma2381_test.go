//go:build linux

package main

import (
 "fmt"
 "slices"
 "testing"
 "time"
)

type ma2381Segment struct{seq uint64;size int64; entries []packEntry}
func ma2381Active(t *testing.T,s *Store)ma2381Segment {
 t.Helper()
 var a ma2381Segment
 _,e:=s.segs.rotate(func(q uint64,es []packEntry,s int64)bool{a=ma2381Segment{q,s,slices.Clone(es)};return false})
 mustOK(t,e)
 if a.seq==0||a.size==0||len(a.entries)==0{t.Fatal("no priced active segment")}
 return a
}
func TestMA2381QuietSegmentAfterSnapshotExpiry(t *testing.T){
 g1CDCSpecific(t,"layout")
 dir:=t.TempDir()
 s:=b4OpenMaint(t,dir)
 mustOK(t,s.CreateBucket("b"))
 want:=map[string][]byte{}
 for i:=range 40{df85Put(t,s,want,fmt.Sprintf("k%03d",i),df85Random(i,8<<10))}
 entries,e:=s.captureSnapshotEntries("b","");mustOK(t,e)
 if len(entries)!=40{t.Fatal("snapshot does not pin original roots")}
 snap:=newUUIDv7()
 mustOK(t,s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:snap,CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:entries}))
 for i:=range 30{k:=fmt.Sprintf("k%03d",i);mustOK(t,s.DeleteObject("b",k));delete(want,k)}
 b4Prune(t,s)
 opt:=df72TestOpts()
 for range 2{
  rep:=df85Pass(t,s,opt)
  if rep.RotatedBytes!=0 || rep.RotateDue!=nil {t.Fatalf("pinned snapshot should keep the incompressible segment live: %+v",rep)}
 }
 df85Age(t,dir,"segments",10000*time.Hour)
 df85Pass(t,s,opt)
 before:=ma2381Active(t,s)
 base:=s.rotGain
 if !base.exact||base.seq!=before.seq||base.size!=before.size{t.Fatal("expected stable paid/no-pay memo control",base)}
 if _,due:=base.dueAt();due{t.Fatal("snapshot-pinned segment is already due")}
 mustOK(t,s.deleteSnapshot(snap))
 after:=ma2381Active(t,s)
 if before.seq!=after.seq||before.size!=after.size||len(before.entries)!=len(after.entries){t.Fatal("snapshot expiry unexpectedly appended segment data")}
 rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
 if !rr.OK(){t.Fatal("post-retention roots not verified")}
 fresh:=s.segPrice(after.seq,after.size,after.entries,rr.liveSet(),opt.BlockLog)
 due,payable:=fresh.dueAt()
 if !payable||maintNow().Before(due){t.Fatal("fresh verified price should cover rent",fresh,due)}
 var rotated,reclaimed int64
 for range 3{r:=df85Pass(t,s,opt);rotated+=r.RotatedBytes;reclaimed+=r.BytesReclaimed}
 t.Logf("MA2381 prior seq=%d size=%d before_gain=%d refreshed_gain=%d quiet_pass_rotated=%d quiet_pass_reclaimed=%d",before.seq,before.size,base.gain,fresh.gain,rotated,reclaimed)
 if rotated!=0{t.Fatal("stale memo not reproduced; inspect automatic refresh before porting")}
 mustOK(t,s.Close())
 s=b4OpenMaint(t,dir)
 for range 4{r:=df85Pass(t,s,opt);rotated+=r.RotatedBytes;reclaimed+=r.BytesReclaimed}
 if rotated<=0||reclaimed<=0{t.Fatal("reopened control did not reprice and reclaim",rotated,reclaimed)}
 t.Logf("MA2381 reopened control rotated=%d reclaimed=%d",rotated,reclaimed)
 mustOK(t,s.Close())
 b4Verify(t,dir,want)
}
