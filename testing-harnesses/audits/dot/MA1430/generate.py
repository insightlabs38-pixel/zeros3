from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1429/src/zeros3.go').read_text()
def swap(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b,1)
swap('var ma1428UseWatermark atomic.Bool\nvar ma1429Rotate atomic.Bool\n\n','')
swap('rawPruneSeq atomic.Uint64','rawPruneSeq atomic.Uint64 // latest durable history-removal frame')
swap('rawProbeResume [2]string // scratch cursor, guarded by maintMu','rawProbeResume [2]string // first deferred raw probe, guarded by maintMu')
swap('type rawSample struct {','type rawSample struct {\n full bool // all sampled-pack records live at the mark')
swap('type rawSampler struct {','type rawSampler struct {\n blockLog uint8')
swap('return &rawSampler{st: st, live: live, comp: newBlockCompressor(true, blockLog)}','return &rawSampler{st: st, live: live, blockLog: blockLog}')
a='if out, codec := r.comp.encode(data); codec != packCodecRaw && len(data) > 0 {'
swap(a,'''// A memo-only or budget-only probe has no compression work.
            if r.comp==nil{r.comp=newBlockCompressor(true,r.blockLog)}
            '''+a)
swap('''	if len(raw) == 0 {
		s.maintRawSaving = nil
		return nil
	}''','''	if len(raw) == 0 {
		s.maintRawSaving = nil
        s.rawProbeResume = [2]string{}
		return nil
	}''')
swap('if ma1429Rotate.Load() {','if s.rawProbeResume != ([2]string{}) {')
swap('for k:=range raw {','pruneSeq:=s.rawPruneSeq.Load()\n for k:=range raw {')
swap('if ma1428UseWatermark.Load() && ok && u.LiveRecords!=u.Records && s.rawPruneSeq.Load()>smp.markSeq{ok=false}',
     '''full:=u.LiveRecords==u.Records
        if ok&&(smp.full!=full||!full&&pruneSeq>smp.markSeq){ok=false}''')
swap('saving: float32(f), markSeq: markSeq}', 'saving: float32(f), markSeq: markSeq, full:full}')
swap('if ma1429Rotate.Load(){s.rawProbeResume=next}','s.rawProbeResume=next')
assert 'ma1429' not in s and 'ma1428' not in s
(p/'src/zeros3.go').write_text(s)
h=(q/'ma1428/src/ma1428_prune_watermark_test.go').read_text().replace('MA1428','MA1430')
h=h.replace('var changes, oldMarkControls int','var oldMarkControls int')
h=h.replace('defer ma1428UseWatermark.Store(false)\n','')
h=h.replace('ma1428UseWatermark.Store(mode == 2)\n','')
h=h.replace('var results [3]state','var results [2]state').replace('for mode := range 3 {','for mode := range 2 {')
h=h.replace('mode == 2 && width','mode == 1 && width')
import re
h,n=re.subn(r'if mode == 1 \{(\s+s\.maintRawSaving = nil)',r'if mode == 0 {\1',h)
assert n==1
h=h.replace('rep.RawCandidateBytes == 0 || (rep.RawProbeBytes > 0) != (mode != 0)','rep.RawCandidateBytes == 0 || rep.RawProbeBytes == 0')
a=h.index('if results[1] != results[2]')
b=h.index('\n\t\t\t\t})',a)
h=h[:a]+'''if results[0]!=results[1]{t.Fatalf("qualified watermark and fresh reference differ: %+v vs %+v",results[0],results[1])}
                '''+h[b:]
h=h.replace('t.Logf("MA1430 changes=%d past_mark_controls=%d", changes, oldMarkControls)','t.Logf("MA1430 past_mark_controls=%d",oldMarkControls)')
assert 'ma1428' not in h and 'changes' not in h and 'results[2]' not in h
(p/'src/ma1430_prune_history_test.go').write_text(h)
t=(q/'ma1429/src/ma1429_watermark_fairness_test.go').read_text().replace('MA1429','MA1430')
a=t.index('ma1428UseWatermark.Store(')
b=t.index('oldLayout :=',a)
t=t[:a]+t[b:]
t=t.replace('var churn [2]int','var churn [1]int').replace('for mode := range 2 {','for mode := range 1 {').replace('ma1429Rotate.Store(mode == 1)\n','')
t=t.replace('if churn[0] >= packs || churn[1] != packs {','if churn[0] != packs {')
t=t.replace('fixture did not distinguish fixed and rotated churn','bounded cursor did not reach all packs')
assert 'ma1429' not in t and 'ma1428' not in t
(p/'src/ma1430_budget_fairness_test.go').write_text(t)
