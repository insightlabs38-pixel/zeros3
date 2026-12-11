from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
def put(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b,1)
put('type rawSample struct {','''var ma1425On atomic.Bool
var ma1425Invalidated, ma1425DeltaPass atomic.Int64

type rawSample struct {
 full bool''')
a='func (s *Store) maintPackUsages(st *packState, live *liveSet) []packUsage {'
put(a,'''func (s *Store) ma1425DropPartial() {
 if !ma1425On.Load(){return}
 for k,sp:=range s.maintRawSaving{
  if !sp.full {delete(s.maintRawSaving,k)}
 }
}

'''+a)
put('''	if g == nil || g != s.graph {
		s.usage = nil
		return packUsagesForState(st, live)
	}
	counts, delta := s.usageDelta(st, live)
	if !delta {
		counts = usageCountsFull(st, live)
	}''','''	if g == nil || g != s.graph {
		s.usage = nil
        s.ma1425DropPartial()
		return packUsagesForState(st, live)
	}
	counts, delta := s.usageDelta(st, live)
	if !delta {
        s.ma1425DropPartial()
		counts = usageCountsFull(st, live)
	} else if ma1425On.Load(){ma1425DeltaPass.Add(1)}''')
a='''		wasLive := oc || om || c.tr.chunks.has(sum) || otm
		if !apply(c.st.best(&sum), wasLive, om || otm, -1) '''
put(a,'''		wasLive := oc || om || c.tr.chunks.has(sum) || otm
        isLive := live.has(sum)
        if ma1425On.Load() && wasLive != isLive && len(s.maintRawSaving)>0 {
            // Selection samples whole physical packs, not just a digest's
            // primary locator. Drop the memo for every old or new copy.
            for _, snap:=range []*packState{c.st,st}{
                var space [4]packLoc
                for _,l:=range snap.appendLocs(space[:0],sum){
                    if int(l.pack)>=len(snap.packs){continue}
                    p:=snap.packs[l.pack]
                    k:=[2]string{p.tier.String(),p.id}
                    if _,ok:=s.maintRawSaving[k];ok{
                        delete(s.maintRawSaving,k)
                        ma1425Invalidated.Add(1)
                    }
                }
            }
        }
		if !apply(c.st.best(&sum), wasLive, om || otm, -1) ''')
put('if !apply(st.best(&sum), live.has(sum), live.hasManifest(sum), 1) {','if !apply(st.best(&sum), isLive, live.hasManifest(sum), 1) {')
put('''		smp, ok := prev[id]
		if !ok || smp.blocks != blockLog+1 {''','''		smp, ok := prev[id]
        currentFull:=u.LiveRecords==u.Records
        if ma1425On.Load() && ok && smp.full!=currentFull{ok=false}
		if !ok || smp.blocks != blockLog+1 {''')
put('smp = rawSample{blocks: blockLog + 1, saving: float32(f)}','smp = rawSample{blocks: blockLog + 1, saving: float32(f), full: currentFull}')
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1422/src/ma1422_raw_history_test.go').read_text().replace('MA1422','MA1425')
a='var changes int'
assert t.count(a)==1
t=t.replace(a,'''var changes,deltaControls,memoControls int
    original:=liveGraphOn
    defer func(){liveGraphOn=original;ma1425On.Store(false)}()
    for _,graph:=range []bool{false,true}{
        liveGraphOn=graph
''')
t=t.replace('var results [2]state','var results [3]state')
t=t.replace('for mode := range 2 {','for mode := range 3 {')
a='s := b4OpenMaint(t, dir)'
assert t.count(a)==1
t=t.replace(a,a+'''
                            ma1425On.Store(mode==2)
                            ma1425Invalidated.Store(0)
                            ma1425DeltaPass.Store(0)
''')
t=t.replace('opt.MaxRewriteBytes = 1','opt.MaxRewriteBytes = 1\n opt.reuse=true')
t=t.replace('(rep.RawProbeBytes > 0) != (mode == 1)','(rep.RawProbeBytes > 0) != (mode != 0)')
a='results[mode] = state'
idx=t.index(a)
t=t[:idx]+'''if graph&&mode==2&&ma1425DeltaPass.Load()>0&&ma1425Invalidated.Load()>0{deltaControls++}
                     '''+t[idx:]
t=t.replace('MA1425 width=%d text=%d drop=%d fresh=%t','MA1425 width=%d text=%d drop=%d graph=%t mode=%d invalidated=%d delta_passes=%d')
t=t.replace('width, coded, drop, mode == 1, rep.PacksWritten','width,coded,drop,graph,mode,ma1425Invalidated.Load(),ma1425DeltaPass.Load(),rep.PacksWritten')
a='mustOK(t, s.Close())'
assert t.count(a)==1
t=t.replace(a,'''if mode==2&&rep.PacksWritten==0{
                        earlier:=ma1425DeltaPass.Load()
                        unchanged,e:=s.maintainOnline(ctx,opt);mustOK(t,e)
                        if graph&&ma1425DeltaPass.Load()>earlier&&unchanged.RawCandidateBytes>0{
                             if unchanged.RawProbeBytes!=0{t.Fatal("unchanged exact graph mark re-probed raw payload")}
                             memoControls++
                        }
                    }
                    '''+a)
a='if results[0].written != results[1].written'
idx=t.index(a)
t=t[:idx]+'''if results[1]!=results[2]{
                    t.Fatalf("candidate disagreed with fresh-sample planning: fresh=%+v candidate=%+v",results[1],results[2])
                }
                '''+t[idx:]
a='t.Logf("MA1425 changes=%d", changes)'
assert t.count(a)==1
t=t.replace(a,'}\n t.Logf("MA1425 changes=%d exercised_graph_delta=%d memo_controls=%d",changes,deltaControls,memoControls)\n if deltaControls==0||memoControls==0{t.Fatal("no exact graph-delta invalidate/reuse controls executed")}')
(p/'src/ma1425_graph_raw_invalidation_test.go').write_text(t)
