from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1302/src/ma1302_test.go').read_text()
s=s.replace('ma1302','ma1304').replace('MA1302CleanPrunePanel','MA1304LargerCheckpointPrune')
src='{"wide", 512, 3}, {"deep", 56, 20}, {"curl-names", 256, 10}'
assert s.count(src)==1
s=s.replace(src,'{"wide-4096",4096,3}')
s=s.replace('j < 8','j < 3')
assert 'j < 3' in s
(p/'src/ma1304_test.go').write_text(s)
