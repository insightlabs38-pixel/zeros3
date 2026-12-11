from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1272/src/ma1272_test.go').read_text().replace('ma1272','ma1278').replace('MA1272','MA1278').replace('FourHeldBodies','CalibratedHeldBodies')
needle='type ma1278Gate struct'
i=s.index(needle)
s=s[:i]+'var ma1278Scratch atomic.Int64\n'+s[i:]
needle='body := NewStream(f, 0, size)'
assert s.count(needle)==1
s=s.replace(needle,needle+'''
 ma1278Scratch.Add(int64(len(body.buf)))
 defer ma1278Scratch.Add(-int64(len(body.buf)))''')
s=s.replace('runtime.GC()\n\t\t\t\tvar before, held runtime.MemStats','runtime.GC();runtime.GC()\n var before, held, heldTwo runtime.MemStats')
needle='runtime.ReadMemStats(&held)\n\t\t\t\tclose(gate.goNow)'
assert s.count(needle)==1
s=s.replace(needle,'''runtime.ReadMemStats(&held)
     runtime.GC();runtime.ReadMemStats(&heldTwo)
     scratch:=ma1278Scratch.Load()
     wantScratch:=int64(0);if mode==1{wantScratch=n*ScratchBytes}
     close(gate.goNow)''')
s=s.replace('wg.Wait()\n\t\t\t\tif !ready','wg.Wait()\n if scratch!=wantScratch||ma1278Scratch.Load()!=0{t.Fatal("scratch ownership or accounting crossed",scratch,wantScratch)}\n if !ready')
needle='increment_live_heap=%d", pair, mode, n, n*bodyBytes, int64(held.HeapAlloc)-int64(before.HeapAlloc))'
assert s.count(needle)==1
s=s.replace(needle, 'heap_base=%d heap_first=%d heap_second=%d delta_first=%d delta_second=%d exact_scratch=%d",pair,mode,n,n*bodyBytes,before.HeapAlloc,held.HeapAlloc,heldTwo.HeapAlloc,int64(held.HeapAlloc)-int64(before.HeapAlloc),int64(heldTwo.HeapAlloc)-int64(before.HeapAlloc),scratch)')
(p/'src/ma1278_test.go').write_text(s)
(p/'src/ma1278_body_test.go').write_text((p.parent/'ma1262/body.go').read_text().replace('package bodytest','package main',1))
