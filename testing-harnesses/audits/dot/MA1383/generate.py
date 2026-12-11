from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
base=(q/'recovery-df7172/src/zeros3.go').read_text()
candidate=(q/'ma1378/src/zeros3.go').read_text()
head='func (s *Store) ListObjectsV2('
sep='// ============================================================================='
span=lambda s:(s.index(head),s.index(sep,s.index(head)))
a,b=span(base);c,d=span(candidate)
(p/'src/zeros3.go').write_text(base[:a]+candidate[c:d]+base[b:])
(p/'src/ma1383_baseline_test.go').write_text('package main\nimport "bytes"\n'+base[a:b].replace(' ListObjectsV2(', ' listMA1383Baseline(',1))
