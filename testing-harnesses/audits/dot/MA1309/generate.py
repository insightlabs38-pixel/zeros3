from pathlib import Path
p=Path(__file__).resolve().parent
base=(p.parent/'recovery-df6970/src/zeros3.go').read_text()
def take(a,b):
 i=base.index(a);j=base.index(b,i);return base[i:j]
parse=take('func parsePruneHistoryPayload(','// removeHistoryLocked').replace('parsePruneHistoryPayload','ma1309Parse',1)
frames=take('func buildPruneFrames(','// ApplyHistoryPrune durably').replace('buildPruneFrames','ma1309Frames',1)
a=take('func (s *Store) applyHistoryPrune(','// applyPruneFrame resolves')
a=a.replace('applyHistoryPrune','ma1309LegacyApply',1)
a=a.replace('buildPruneFrames(res.Versions','ma1309Frames(res.Versions').replace('parsePruneHistoryPayload(payload)','ma1309Parse(payload)')
t=(p/'fixture.go.txt').read_text().replace('// INSERT LEGACY APPLY',parse+'\n'+frames+'\n'+a)
(p/'src/ma1309_test.go').write_text(t)
