from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1418/src/ma1418_gated_index_test.go').read_text()
begin=s.index('func ma1418FinishStock(')
t=s[begin:].replace('ma1418FinishStock','ma1420FinishStock')
(p/'src/ma1420_reference_test.go').write_text('package main\nimport ("hash/crc32"; "os")\n\n'+t)
