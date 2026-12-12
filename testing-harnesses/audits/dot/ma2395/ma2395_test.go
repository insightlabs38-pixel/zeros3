//go:build linux

package main

import (
 "fmt"
 "testing"
 "time"
)

func TestMA2395QuietPriceUnrelatedMarks(t *testing.T) {
 for _,reuse:=range []bool{false,true}{t.Run(fmt.Sprint(reuse),func(t *testing.T){
    ma2395Reuse=reuse
    defer func(){ma2395Reuse=false}()
    g1CDCSpecific(t,"layout")
    dir:=t.TempDir()
    s:=b4OpenMaint(t,dir)
    mustOK(t,s.CreateBucket("b"))
    want:=map[string][]byte{}
    for i:=0;i<40;i++ {df85Put(t,s,want,fmt.Sprintf("k%03d",i),df85Random(i,16<<10))}
    entries,e:=s.captureSnapshotEntries("b","");mustOK(t,e)
    opt:=df72TestOpts()
    for range 2{df85Pass(t,s,opt)}
    established:=s.rotGain
    if !established.exact||!established.sampleOK||established.seq==0 {t.Fatal("quiet price not established",established)}
    ma2395Reused,ma2395Priced=0,0
    const passes=16
    var elapsed time.Duration
    for i:=0;i<passes;i++{
       snap:=newUUIDv7()
       mustOK(t,s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:snap,CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:entries}))
       // Publish a snapshot of existing live data, then retire it through the
       // real event-stamped deletion path before the mark.
       mustOK(t,s.deleteSnapshot(snap))
       b:=time.Now();r:=df85Pass(t,s,opt);elapsed+=time.Since(b)
       if r.RotatedBytes!=0||s.rotGain.seq!=established.seq||s.rotGain.gain!=established.gain{t.Fatal("unrelated publication changed live price")}
    }
    hits,priced:=ma2395Reused,ma2395Priced
    if reuse&&(hits!=passes||priced!=0)||!reuse&&(hits!=0||priced!=passes){t.Fatalf("hits=%d repriced=%d",hits,priced)}
    opt.BlockLog=packBlockMinLog
    df85Pass(t,s,opt)
    if s.rotGain.blocks!=opt.BlockLog||ma2395Priced!=priced+1{t.Fatal("changed block compression must be repriced")}
    t.Logf("MA2395 reuse=%v cleanMarks=%d sampler_calls=%d exact_reuses=%d steady_pass_ns=%d",reuse,passes,priced,hits,elapsed.Nanoseconds())
    mustOK(t,s.Close())
    b4Verify(t,dir,want)
 })}
}

func TestMA2395QuietPriceTrueLiveness(t *testing.T) {
 ma2395Reuse=true
 defer func(){ma2395Reuse=false}()
 // Repeat both real retirement boundaries with the reuse policy actually on.
 TestMA2390QuietPriceRefresh(t)
}
