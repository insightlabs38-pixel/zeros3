from pathlib import Path
import sys
owner, pressure, out = map(Path, sys.argv[1:])
s=owner.read_text()
def swap(src,a,b):
    if src.count(a)!=1:
        raise SystemExit(f"ambiguous marker {a}: {src.count(a)}")
    return src.replace(a,b)
s=swap(s,'''type rgPreEst struct {
	est int64
	ops []dwDcoreOp
}''','''var ma3174Mode atomic.Bool
var ma3174Dropped,ma3174Slots,ma3174Predicted atomic.Int64

type rgPreEst struct {
    est int64
    ops []dwDcoreOp
    trimmed bool
}''')
s=swap(s,'''		us := g.predictSingles(m, lt)
		if rgPredictTamper != nil {''','''        us := g.predictSingles(m, lt)
        if ma3174Mode.Load() && us!=nil && !g.pol.Region.Union && rgPredictTamper==nil {
            ma3174Predicted.Add(1)
            for _,c:=range lt.cands[:rgVerifyWidth(len(lt.cands),g.rs.p.Verify,g.pol.Candidates)]{
                u:=c.u
                if slices.Contains(us,u){continue}
                key:=[2]int32{lt.v,u}
                if e,ok:=g.preEst[key];ok&&len(e.ops)>0{
                    ma3174Dropped.Add(1)
                    ma3174Slots.Add(int64(cap(e.ops)))
                    e.ops,e.trimmed=nil,true
                    g.preEst[key]=e
                }
            }
        }
        if rgPredictTamper != nil {''')
s=swap(s,'rgPreEst{dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{}).Est, ops}','rgPreEst{est: dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{}).Est, ops: ops}')
s=swap(s,'rgPreEst{triEst[i][k], ops}','rgPreEst{est: triEst[i][k], ops: ops}')
s=swap(s,'if pe, ok := g.preEst[[2]int32{v, u}]; ok && loc == 0 && need == nil {','if pe, ok := g.preEst[[2]int32{v, u}]; ok && !pe.trimmed && loc == 0 && need == nil {')
s=swap(s,'''			if g.vops[v] == nil {
				g.vops[v] = map[int32][]dwDcoreOp{}
			}
			g.vops[v][u] = pe.ops''','''            if !pe.trimmed{
                if g.vops[v] == nil {g.vops[v] = map[int32][]dwDcoreOp{}}
                g.vops[v][u] = pe.ops
            }''')
(out/'zeros3.go').write_text(s)
t=pressure.read_text().replace('TestMA3148NPMPressure','TestMA3174NPMEstimateTrim')
a=t.index('\tma3123Mode.Store')
b=t.index('\tdone, settled',a)
t=t[:a]+'''    ma3174Mode.Store(arm==1)
    defer ma3174Mode.Store(false)
    ma3174Dropped.Store(0)
    ma3174Slots.Store(0)
    ma3174Predicted.Store(0)
'''+t[b:]
t=t.replace('MA3148_RESULT','MA3174_RESULT').replace('raw=%d compact=%d refused=%d','dropped=%d slots=%d predicted=%d').replace('ma3123Raw.Load(), ma3123Packed.Load(), ma3123Rejected.Load()','ma3174Dropped.Load(), ma3174Slots.Load(), ma3174Predicted.Load()')
mark='\tt.Logf("MA3174_RESULT'
a=t.index(mark)
t=t[:a]+'''    if rep.Applied!=31||rep.Written!=481114||fmt.Sprintf("%x",outcome)!="92e2a9c078eac92e16eaf368bcae85ef6876323a68611e30a4646dcb818cacd9"{t.Fatal("owner output drifted",rep.Applied,rep.Written,outcome)}
    if arm==1 && (ma3174Dropped.Load()==0||ma3174Slots.Load()==0){t.Fatal("trim path was not exercised")}
'''+t[a:]
(out/'audit_npm_estimate_trim_test.go').write_text(t)
