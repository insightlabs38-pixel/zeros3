from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1059/receipt_test.go').read_text().replace('ma1059','ma1075').replace('MA1059','MA1075')
s=s.replace(';"sync/atomic"','').replace(';"reflect"','').replace('var ma1075Mode atomic.Int64','')
s=s.replace('var want [32]byte;var ws ncNumcoreEncStats','')
s=s.replace('for r:=range 3 {\n    for _,mode:=range [][]int64{{0,1,0},{1,0,0},{0,0,1}}[r] {\n     ma1075Mode.Store(mode)','for range 1 {\n    for range 1 {')
s=s.replace('if want==([32]byte{}) {want=sha;ws=*st}\n     if sha!=want||!reflect.DeepEqual(ws,*st){t.Fatal("exact native container or selection changed")}','')
s=s.replace('at=time.Now();d,e:=ob.DecodeTo(ctx,h,resolver,ncNumcoreDecOpts{});dec:=time.Since(at)','runtime.ReadMemStats(&m);at=time.Now();d,e:=ob.DecodeTo(ctx,h,resolver,ncNumcoreDecOpts{});dec:=time.Since(at);runtime.ReadMemStats(&k);dealloc:=k.TotalAlloc-m.TotalAlloc')
s=s.replace('round=%d mode=%d','paircase=%s').replace('alloc=%d encode=%d decode=%d','alloc=%d dec_alloc=%d encode=%d decode=%d')
s=s.replace('z[0],n,r,mode,out.Len(),st.ModeCount[ncNumcoreMPred],alloc,enc.Nanoseconds(),dec.Nanoseconds(),sha','z[0],n,os.Getenv("MA1075_LANE"),out.Len(),st.ModeCount[ncNumcoreMPred],alloc,dealloc,enc.Nanoseconds(),dec.Nanoseconds(),sha')
assert 'ma1075Mode' not in s and 'paircase=' in s
for k in ('base','stack'):(p/k/'ma1075_test.go').write_text(s)
