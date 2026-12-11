from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1281/src/zeros3.go').read_text()
a='cut := len(snapshot.data) - packFooterSize'
assert s.count(a)==1
s=s.replace(a,'''if !ma1285Enabled.Load() {
   snapshot.upload=sha256.Sum256(snapshot.data)
   return snapshot,nil
 }
 '''+a)
a='if id.bodySHA != prepared.body'
i=s.index(a)
j=s.rindex('if prepared != nil {',0,i)
s=s[:j]+s[j:].replace('if prepared != nil {','if prepared != nil && ma1285Enabled.Load() {',1)
a='io.NewSectionReader(f, 0, m.info.size)'
# Only the offload source is measured, not other callers.
i=s.index('func (s *Store) offloadObject(')
j=s.index('func writeRemoteStub(',i)
section=s[i:j]
assert section.count(a)==1
section=section.replace(a,'io.NewSectionReader(ma1285At{ReaderAt:f}, 0, m.info.size)')
for k,hook in enumerate(('hookRemoteBeforeUpload','hookRemoteAfterUpload','hookRemoteVerified')):
 a='fireTestHook('+hook+')'
 assert section.count(a)==1
 section=section.replace(a,'ma1285Times[%d]=time.Since(ma1285Start).Nanoseconds()\n'%k+a)
s=s[:i]+section+s[j:]
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1269/src/ma1269_test.go').read_text().replace('ma1269','ma1285').replace('MA1269','MA1285').replace('OffloadPhaseBreakdown','SnapshotProofFullTiming')
t=t.replace('pair := range 4','pair := range 6')
a='''expected := q.PackBytes * 2
						single := strings.HasPrefix(lane.name, "single-")
						if single && mode == 1 {'''
assert t.count(a)==1
t=t.replace(a,'''expected := q.PackBytes * 2
                       if strings.HasPrefix(lane.name,"single-"){''')
(p/'src/ma1285_test.go').write_text(t)
