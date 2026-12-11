from pathlib import Path
import re
p=Path(__file__).resolve().parent
q=p.parent
source=(q/'recovery-df7172/src/zeros3.go').read_text()
def func(mark):
 a=source.index(mark)
 b=source.index('\n}',a)+2
 return source[a:b]
lookup={
 'buildPruneFrames':'func buildPruneFrames(',
 'applyHistoryPrune':'func (s *Store) applyHistoryPrune(',
 'applyPruneFrame':'func (s *Store) applyPruneFrame(',
 'commitPruneFrame':'func (s *Store) commitPruneFrame(',
 'parsePruneHistoryPayload':'func parsePruneHistoryPayload(',
 'planHistoryRemoval':'func (s *Store) planHistoryRemoval(',
 'histFindCK':'func (s *Store) histFindCK(',
 'decodeHistory':'func (g *nsGen) decodeHistory(',
 'markMemoForget':'func (s *Store) markMemoForget(',
}
forms='\n\n'.join(func(m) for m in lookup.values())
for n in lookup:
 forms=re.sub(r'\b'+n+r'\b','ma1335Legacy'+n[0].upper()+n[1:],forms)
(p/'src/ma1335_trial_test.go').write_text('package main\nimport("bytes";"encoding/json";"errors";"fmt";"unicode/utf8";"encoding/binary";"time";"maps";"uuid";"crypto/sha256")\n'+forms)
t=(q/'ma1324/src/ma1324_test.go').read_text()
t=t.replace('TestMA1324DurableProjection','TestMA1335CompactDurablePrune')
t=t.replace('copyStore.applyHistoryPrune','copyStore.ma1335LegacyApplyHistoryPrune')
t=t.replace('copyStore.ma1324Apply','copyStore.applyHistoryPrune')
a='root, s := pruneFixture(t, keys, lane.versions)'
assert t.count(a)==1
t=t.replace(a,a+'\n if !slices.Contains(s.formatSnapshot().Features,manifestCompactFeature){t.Fatal("expected actual DF71 compact manifest fence")}')
t=t.replace('"runtime"','"runtime"\n"slices"')
(p/'src/ma1335_test.go').write_text(t)
