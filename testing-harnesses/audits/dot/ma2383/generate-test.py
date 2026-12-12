from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2381','MA2383').replace('ma2381','ma2383')
a='func TestMA2383QuietSegmentAfterSnapshotExpiry(t *testing.T){'
b='''func TestMA2383PriceMarkRefresh(t *testing.T){
 for _,lane:=range []string{"stock-direct","refresh-direct","refresh-after-mark"}{
  t.Run(lane,func(t *testing.T){
   refresh:=lane!="stock-direct";ma2383Refresh.Store(refresh)
   defer ma2383Refresh.Store(false)
   ma2383Reprice(t,lane,refresh)
  })
 }
}

func ma2383Reprice(t *testing.T,lane string,refresh bool){'''
assert s.count(a)==1
s=s.replace(a,b)
a=''' mustOK(t,s.deleteSnapshot(snap))
 after:=ma2383Active(t,s)'''
b=''' beforeStable:=ma2383Prices.Load()
 df85Pass(t,s,opt)
 if ma2383Prices.Load()!=beforeStable{t.Fatal("unchanged quiet mark unnecessarily repriced")}
 if lane=="refresh-after-mark"{
  oldHook:=testHook
  defer func(){testHook=oldHook}()
  called:=false
  testHook=func(stage string){
   if oldHook!=nil{oldHook(stage)}
   if stage==hookMaintCondemned&&!called{
    called=true
    mustOK(t,s.deleteSnapshot(snap))
   }
  }
  r:=df85Pass(t,s,opt)
  testHook=oldHook
  if !called||r.RotatedBytes!=0{t.Fatal("post-mark expiry used a price from a later epoch")}
 }else{mustOK(t,s.deleteSnapshot(snap))}
 after:=ma2383Active(t,s)'''
assert s.count(a)==1
s=s.replace(a,b)
a=''' if rotated!=0{t.Fatal("stale memo not reproduced; inspect automatic refresh before porting")}
 mustOK(t,s.Close())'''
b=''' if refresh{
  if rotated<=0||reclaimed<=0{t.Fatal("complete newer mark failed to refresh and reclaim",rotated,reclaimed)}
  mustOK(t,s.Close())
  b4Verify(t,dir,want)
  return
 }
 if rotated!=0{t.Fatal("stale memo not reproduced; inspect automatic refresh before porting")}
 mustOK(t,s.Close())'''
assert s.count(a)==1
s=s.replace(a,b)
Path(sys.argv[2]).write_text(s)
