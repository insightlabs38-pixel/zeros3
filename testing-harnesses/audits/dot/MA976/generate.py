from pathlib import Path
p=Path(__file__).resolve().parent
engine=(p.parent/'ma967/src/zeros3.go').read_text().replace('ma967','ma976')
s=(p.parent/'ma971/src/zeros3.go').read_text()
a='type repChanWriter struct {'
b='// openObjectReader is the one read-path selection:'
part=s[s.index(a):s.index(b)]
mark='ma971Mode.Load() && call.Rep.Kind == repKindSQLite'
assert part.count(mark)==1
part=part.replace(mark,'call.Rep.Kind == repKindSQLite').replace('0 < length && length < int64(repStreamPiece)','0 < length && length <= 16<<10')
(p/'src'/'zeros3.go').write_text(engine[:engine.index(a)]+part+engine[engine.index(b):])
q=(p.parent/'ma967/src/ma967_test.go').read_text().replace('MA967','MA976').replace('ma967','ma976').replace('../data/','../../ma967/data/')
assert 'min(2001,' in q
(p/'src'/'ma976_test.go').write_text(q)
