from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1425/src/zeros3.go').read_text()
i=s.index('func (s *Store) usageDelta(')
j=s.index('// PackSummary aggregates',i)
t=s[i:j]
a='''	if c == nil || c.g != g || g.flipC == nil || len(st.packs) < len(c.st.packs) || !slices.Equal(st.gone, c.st.gone) {
		return nil, false
	}'''
assert t.count(a)==1
t=t.replace(a,'''    ma1433Reason="delta"
    switch{
    case c==nil: ma1433Reason="no prior usage snapshot"
    case c.g!=g: ma1433Reason="mark rebuilt the graph"
    case g.flipC==nil: ma1433Reason="graph has no available flip set"
    case len(st.packs)<len(c.st.packs): ma1433Reason="pack table shrank"
    case !slices.Equal(st.gone,c.st.gone): ma1433Reason="retired-pack set changed"
    }
    if ma1433Reason!="delta"{return nil,false}''',1)
for a,d in [
 ('if a, b := &c.st.packs[i], &st.packs[i]; a.id != b.id || a.tier != b.tier {','pack identities changed'),
 ('if ix.disk != nil || ix.run != nil {','new persisted locator level'),
 ('if len(redo) > max(1<<12, g.chunks.live/4) {','changed-key budget'),
 ('if !apply(c.st.best(&sum), wasLive, om || otm, -1) {','old count inconsistency'),
 ('if !apply(st.best(&sum), isLive, live.hasManifest(sum), 1) {','new count inconsistency')
]:
 assert t.count(a)==1,a
 t=t.replace(a,a+'\n ma1433Reason="'+d+'"')
s=s[:i]+'var ma1433Reason string\n\n'+t+s[j:]
a='if g == nil || g != s.graph {'
i=s.index('func (s *Store) maintPackUsages(')
assert s[i:s.index('func (s *Store) usageDelta(',i)].count(a)==1
s=s[:i]+s[i:].replace(a,a+'\n ma1433Reason="live graph unavailable to usage accounting"',1)
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1426/src/ma1426_duplicate_memo_test.go').read_text().replace('MA1426','MA1433')
a='''t.Fatal("no incremental mark", m1.GraphMark)'''
assert t.count(a)==1
t=t.replace(a,'''t.Logf("MA1433 graph_mark=%s usage_delta=%d fallback=%q",m1.GraphMark,ma1425DeltaPass.Load(),ma1433Reason)
      vr,e:=s.Verify(true);mustOK(t,e);if !vr.OK(){t.Fatal("deep proof failed after diagnostic")}
      return''')
(p/'src/ma1433_duplicate_diagnostic_test.go').write_text(t)
