from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
def swap(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b,1)
swap('type rawSample struct {','''var ma1428UseWatermark atomic.Bool

type rawSample struct {
    markSeq uint64''')
note='maintRawSaving map[[2]string]rawSample'
swap(note,'rawPruneSeq atomic.Uint64\n '+note)
a='''	if _, err := s.appendMutationFrameLocked(recordTypePruneHistory, payload); err != nil {
		return err
	}
	apply()
	res.VersionsPruned += removed'''
swap(a,'''	seq,err := s.appendMutationFrameLocked(recordTypePruneHistory, payload)
    if err != nil { return err }
	apply()
    if removed>0 { s.rawPruneSeq.Store(seq) }
	res.VersionsPruned += removed''')
swap('s.maintScreenRaw(st, live, raw, opt.BlockLog, rep)','s.maintScreenRaw(st, live, raw, opt.BlockLog, ep.jSeq, rep)')
swap('raw []packUsage, blockLog uint8, rep *MaintReport) []packUsage {','raw []packUsage, blockLog uint8, markSeq uint64, rep *MaintReport) []packUsage {')
swap('''		if !ok || smp.blocks != blockLog+1 {''', '''        // Compare against the memo's mark rather than the mutable latest
        // sequence. A concurrent prune must never label an old mark fresh.
        if ma1428UseWatermark.Load() && ok && u.LiveRecords!=u.Records && s.rawPruneSeq.Load()>smp.markSeq{ok=false}
		if !ok || smp.blocks != blockLog+1 {''')
swap('rawSample{blocks: blockLog + 1, saving: float32(f)}','rawSample{blocks: blockLog + 1, saving: float32(f), markSeq: markSeq}')
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1422/src/ma1422_raw_history_test.go').read_text().replace('MA1422','MA1428')
t=t.replace('var changes int','var changes,oldMarkControls int\n defer ma1428UseWatermark.Store(false)')
t=t.replace('var results [2]state','var results [3]state')
t=t.replace('for mode := range 2 {','for mode := range 3 {')
t=t.replace('s := b4OpenMaint(t, dir)','s := b4OpenMaint(t, dir)\n ma1428UseWatermark.Store(mode==2)')
a='first, e := s.maintainOnline(ctx, opt)'
assert t.count(a)==1
t=t.replace(a,'''var oldMark reachabilityResult
                 preserveOld:=mode==2&&width==2048&&drop==12
                 if preserveOld {oldMark,e=s.reachabilityScan(false,nil);mustOK(t,e)}
                 '''+a)
a='mustOK(t, s.ApplyHistoryPrune(&prune))'
assert t.count(a)==1
t=t.replace(a,a+'''
                 if preserveOld{
                    if s.rawPruneSeq.Load()<=first.MarkSeq{t.Fatal("prune sequence did not advance")}
                    oldLive:=oldMark.liveSet()
                    s.maintRawSaving=nil
                    var stale MaintReport
                    _=s.maintScreenRaw(s.packSnap(),oldLive,s.packUsagesLive(oldLive),0,first.MarkSeq,&stale)
                    if stale.RawProbeBytes==0{t.Fatal("did not simulate past-mark sampling")}
                    for _,memo:=range s.maintRawSaving{
                        if memo.markSeq!=first.MarkSeq{t.Fatal("past-mark sample stamped as new")}
                    }
                    oldMarkControls++
                 }
''')
t=t.replace('(rep.RawProbeBytes > 0) != (mode == 1)','(rep.RawProbeBytes > 0) != (mode != 0)')
t=t.replace('fresh=%t written=', 'mode=%d written=').replace('width, coded, drop, mode == 1, rep.PacksWritten','width,coded,drop,mode,rep.PacksWritten')
i=t.index('if results[0].written != results[1].written')
t=t[:i]+'''if results[1]!=results[2]{t.Fatalf("history watermark and fresh reference differ: %+v vs %+v",results[1],results[2])}
                '''+t[i:]
t=t.replace('t.Logf("MA1428 changes=%d", changes)','t.Logf("MA1428 changes=%d past_mark_controls=%d",changes,oldMarkControls)\n if oldMarkControls!=3{t.Fatal("missing past-mark controls",oldMarkControls)}')
(p/'src/ma1428_prune_watermark_test.go').write_text(t)
